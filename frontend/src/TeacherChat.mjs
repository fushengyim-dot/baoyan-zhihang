import React, { useEffect, useRef, useState } from 'react';
import { TeacherNav } from './TeacherNav.mjs';
import { LoginRequired, TeacherAccount } from './TeacherLogin.mjs';
import {goHome} from './auth.mjs';
import { createSSEParser } from './sse.mjs';

const h = React.createElement;

async function request(path, options = {}) {
  const response = await fetch(path, { credentials: 'same-origin', ...options });
  const body = await response.json().catch(() => null);
  return { status: response.status, body };
}

const loginNote = '教师对话会用你配置的提示词与技能回答；技能里挂的工具（含 MCP）由助手按需调用，本页会把调用结果显示出来。';
const toolLabel = { success: '成功', denied: '被拒绝', error: '失败' };

export function TeacherChat() {
  const [account, setAccount] = useState(null);
  const [loading, setLoading] = useState(true);
  const [authError, setAuthError] = useState('');
  const [sessions, setSessions] = useState([]);
  const [sessionID, setSessionID] = useState('');
  const [messages, setMessages] = useState([]);
  const [question, setQuestion] = useState('');
  const [streaming, setStreaming] = useState(false);
  const [draft, setDraft] = useState('');
  const [citations, setCitations] = useState([]);
  const [skills, setSkills] = useState([]);
  const [tools, setTools] = useState([]);
  const [evidenceMissing, setEvidenceMissing] = useState(false);
  const [detail, setDetail] = useState(null);
  const [error, setError] = useState('');
  const [composing, setComposing] = useState(false);
  const controller = useRef(null);

  async function loadAccount() {
    setLoading(true);
    setAuthError('');
    const { status, body } = await request('/api/v1/accounts/me');
    if (status === 200 && body?.code === 'OK') {
      if (body.data.role !== 'teacher') { goHome(body.data.role); setLoading(false); return; }
      setAccount(body.data);
    }
    else {
      setAccount(null);
      if (status !== 401) setAuthError('登录服务暂时不可用，请稍后重试。');
    }
    setLoading(false);
  }

  async function loadSessions() {
    const { status, body } = await request('/api/v1/chat/sessions');
    if (status === 200 && body?.code === 'OK') setSessions(body.data?.items ?? []);
  }

  useEffect(() => { void loadAccount(); }, []);
  useEffect(() => { if (account?.role === 'teacher') void loadSessions(); }, [account]);

  function resetThread() {
    setSessionID(''); setMessages([]); setCitations([]); setSkills([]); setTools([]);
    setEvidenceMissing(false); setDraft(''); setDetail(null); setError('');
  }

  // 同学生端：新建会话先不落库，第一次提问时用问题内容命名，避免列表重名。
  function startNewSession() {
    resetThread();
    setComposing(true);
  }

  async function createSession(title) {
    const { status, body } = await request('/api/v1/chat/sessions', {
      method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ title }),
    });
    if (status !== 201 || body?.code !== 'OK') return null;
    setSessions((prev) => [body.data, ...prev]);
    return body.data;
  }

  async function openSession(id) {
    setSessionID(id);
    setComposing(false); setDraft(''); setDetail(null); setError('');
    const { status, body } = await request(`/api/v1/chat/sessions/${id}/messages`);
    if (status !== 200 || body?.code !== 'OK') { setError('会话不存在或已不属于当前账号。'); return; }
    const items = body.data?.items ?? [];
    setMessages(items.map((item) => ({ role: item.role, body: item.body })));
    const last = [...items].reverse().find((item) => item.role === 'assistant');
    let stored = [];
    try { stored = JSON.parse(last?.citations ?? '[]'); } catch { stored = []; }
    setCitations(Array.isArray(stored) ? stored : []);
    setSkills([]); setTools([]);
  }

  async function send(event) {
    event?.preventDefault?.();
    const text = question.trim();
    if ((!sessionID && !composing) || !text || streaming) return;
    let sid = sessionID;
    if (!sid) {
      const created = await createSession(text.slice(0, 20));
      if (!created) { setError('创建会话失败，请稍后重试。'); return; }
      sid = created.id;
      setSessionID(sid);
      setComposing(false);
    }
    setStreaming(true); setError(''); setCitations([]); setSkills([]); setTools([]);
    setEvidenceMissing(false); setDraft('');
    setMessages((prev) => [...prev, { role: 'user', body: text }]);
    setQuestion('');
    const abort = new AbortController();
    controller.current = abort;
    try {
      const response = await fetch(`/api/v1/chat/sessions/${sid}/messages`, {
        method: 'POST', credentials: 'same-origin',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ question: text }), signal: abort.signal,
      });
      if (!response.ok || !response.body) {
        setError(response.status === 404 ? '会话不存在或已不属于当前账号。' : '回答服务暂时不可用，请稍后重试。');
        return;
      }
      let answer = '';
      const parser = createSSEParser((frame) => {
        if (frame.type === 'meta' && frame.meta) {
          setCitations(frame.meta.citations ?? []);
          setSkills(frame.meta.skills ?? []);
          setTools(frame.meta.tools ?? []);
          setEvidenceMissing(Boolean(frame.meta.evidence_missing));
        } else if (frame.type === 'delta') {
          answer += frame.delta;
          setDraft(answer);
        } else if (frame.type === 'error') {
          setError(frame.error || '回答中断，请重试。');
        }
      });
      const reader = response.body.getReader();
      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        parser.push(value);
      }
      parser.flush();
      if (answer) setMessages((prev) => [...prev, { role: 'assistant', body: answer }]);
    } catch (streamError) {
      if (streamError?.name !== 'AbortError') setError('流式连接中断，请重试。');
    } finally {
      setStreaming(false);
      controller.current = null;
    }
  }

  async function openCitation(citation) {
    if (!citation?.chunk_id) return;
    const { status, body } = await request(`/api/v1/knowledge/chunks/${encodeURIComponent(citation.chunk_id)}`);
    setDetail(status === 200 && body?.code === 'OK' ? body.data : { body: '这条引用暂时读不到原文。' });
  }

  return h('main', { className: 'teacher-documents teacher-chat' },
    h('header', { className: 'portal-header' },
      h('div', null,
        h('p', { className: 'portal-kicker' }, '教师工作区'),
        h('h1', null, 'AI 对话'),
        h('p', null, '就你发布的资料提问：回答先给引用，再给结论；挂载了工具的技能会把调用结果列出来。')),
      h(TeacherNav, { active: '/teacher-chat' })),
    loading ? h('p', { role: 'status' }, '正在检查登录状态…')
      : authError ? h('section', null, h('p', { role: 'alert' }, authError), h('button', { onClick: () => void loadAccount() }, '重新检查登录'))
        : !account ? h(LoginRequired, { note: loginNote })
          : account.role !== 'teacher' ? h('p', { role: 'alert' }, '该页面仅限教师使用。')
            : h(React.Fragment, null,
              h(TeacherAccount, { username: account.username, role: account.role, onSignedOut: () => { resetThread(); setSessions([]); void loadAccount(); } }),
              h('section', { className: 'chat-knowledge-layout', 'aria-label': '教师对话' },
                h('aside', { className: 'chat-sessions', 'aria-label': '我的会话' },
                  h('button', { type: 'button', onClick: () => startNewSession() }, '新建会话'),
                  h('ul', null, sessions.map((session) => h('li', { key: session.id },
                    h('button', {
                      type: 'button', className: session.id === sessionID ? 'active' : undefined,
                      onClick: () => void openSession(session.id),
                    }, session.title))))),
                h('section', { className: 'chat-thread', 'aria-label': '对话' },
                  (!sessionID && !composing) ? h('p', { className: 'chat-empty' }, '先新建或打开一个会话，再提问。')
                    : h(React.Fragment, null,
                      skills.length ? h('p', { className: 'chat-skills' }, `本次使用的技能：${skills.join('、')}`) : null,                      tools.length ? h('ul', { className: 'chat-tools', 'aria-label': '本轮工具调用' },
                        ...tools.map((tool, index) => h('li', { key: `${tool.tool}-${index}` },
                          h('strong', null, tool.tool), `：${toolLabel[tool.status] ?? tool.status}`,
                          tool.detail ? `（${tool.detail}）` : ''))) : null,
                      citations.length ? h('ol', { className: 'chat-citations' }, ...citations.map((citation) =>
                        h('li', { key: citation.chunk_id },
                          h('button', { type: 'button', className: 'text-button', onClick: () => void openCitation(citation) },
                            `[${citation.ordinal}] ${citation.title}`),
                          citation.heading_path ? h('span', null, ` · ${citation.heading_path}`) : null,
                          h('p', null, citation.excerpt)))) : null,
                      evidenceMissing ? h('p', { role: 'status' }, '本次没有检索到可引用资料，助手没有作答。') : null,
                      ...messages.map((message, index) => h('article', {
                        key: `${message.role}-${index}`, className: `chat-message ${message.role}`,
                      }, h('h2', null, message.role === 'user' ? '我' : '助手'), h('p', null, message.body))),
                      draft ? h('article', { className: 'chat-message assistant streaming' },
                        h('h2', null, '助手'), h('p', null, draft)) : null),
                  detail ? h('aside', { className: 'chat-citation-detail', 'aria-label': '引用原文' },
                    h('h2', null, '引用原文'),
                    h('p', null, detail.body || detail.text || '（无正文）'),
                    h('button', { type: 'button', className: 'text-button', onClick: () => setDetail(null) }, '关闭')) : null,
                  h('form', { className: 'chat-form', onSubmit: send },
                    h('label', null, '提问', h('textarea', {
                      value: question, maxLength: 400, rows: 3, disabled: streaming || (!sessionID && !composing),
                      onChange: (event) => setQuestion(event.target.value),
                      placeholder: '例如：今年升学材料里，成绩排名前 20% 的学生还需要准备哪些补充材料？',
                    })),
                    h('button', { type: 'submit', disabled: streaming || (!sessionID && !composing) || !question.trim() },
                      streaming ? '正在回答…' : '发送')),
                  error ? h('p', { role: 'alert', className: 'chat-error' }, error) : null))));
}
