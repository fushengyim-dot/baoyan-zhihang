import React, {useEffect, useRef, useState} from 'react';
import {StudentNav} from './StudentNav.mjs';

const h = React.createElement;

async function jsonRequest(path, options = {}) {
  const response = await fetch(path, {credentials: 'same-origin', ...options});
  const body = await response.json().catch(() => null);
  return {status: response.status, body};
}

// parseSSE turns a chunk stream into data frames; partial frames are buffered.
function createSSEParser(onEvent) {
  let buffer = '';
  const decoder = new TextDecoder();
  return {
    push(chunk) {
      buffer += decoder.decode(chunk, {stream: true});
      let index;
      while ((index = buffer.indexOf('\n\n')) >= 0) {
        const block = buffer.slice(0, index);
        buffer = buffer.slice(index + 2);
        for (const line of block.split('\n')) {
          if (!line.startsWith('data:')) continue;
          try {
            onEvent(JSON.parse(line.slice(5).trim()));
          } catch {
            // A malformed frame must not break the rest of the stream.
          }
        }
      }
    },
    flush() {
      const rest = buffer.trim();
      buffer = '';
      if (!rest) return;
      for (const line of rest.split('\n')) {
        if (!line.startsWith('data:')) continue;
        try {
          onEvent(JSON.parse(line.slice(5).trim()));
        } catch {
          // ignore trailing partial frames
        }
      }
    },
  };
}

export function StudentChat() {
  const [sessions, setSessions] = useState([]);
  const [sessionID, setSessionID] = useState('');
  const [messages, setMessages] = useState([]);
  const [question, setQuestion] = useState('');
  const [streaming, setStreaming] = useState(false);
  const [error, setError] = useState('');
  const [citations, setCitations] = useState([]);
  const [skills, setSkills] = useState([]);
  const [evidenceMissing, setEvidenceMissing] = useState(false);
  const [draft, setDraft] = useState('');
  const controller = useRef(null);

  useEffect(() => {
    jsonRequest('/api/v1/chat/sessions').then(({status, body}) => {
      if (status === 200 && body?.code === 'OK') setSessions(body.data?.items ?? []);
      else if (status === 401) setError('请先用学生账号登录。');
    });
  }, []);

  async function createSession() {
    const {status, body} = await jsonRequest('/api/v1/chat/sessions', {
      method: 'POST', headers: {'Content-Type': 'application/json'}, body: JSON.stringify({title: '新会话'}),
    });
    if (status !== 201 || body?.code !== 'OK') {
      setError('创建会话失败，请稍后重试。');
      return;
    }
    setSessions(prev => [body.data, ...prev]);
    setSessionID(body.data.id);
    setMessages([]);
    setCitations([]);
    setDraft('');
    setError('');
  }

  async function openSession(id) {
    setSessionID(id);
    setError('');
    setDraft('');
    const {status, body} = await jsonRequest(`/api/v1/chat/sessions/${id}/messages`);
    if (status === 200 && body?.code === 'OK') {
      const items = body.data?.items ?? [];
      setMessages(items.map(item => ({role: item.role, body: item.body})));
      const lastAssistant = [...items].reverse().find(item => item.role === 'assistant');
      let stored = [];
      try {
        stored = JSON.parse(lastAssistant?.citations ?? '[]');
      } catch {
        stored = [];
      }
      setCitations(Array.isArray(stored) ? stored : []);
    } else if (status === 404) {
      setError('会话不存在或已不属于当前账号。');
    }
  }

  async function send(event) {
    event?.preventDefault?.();
    const text = question.trim();
    if (!sessionID || !text || streaming) return;
    setStreaming(true);
    setError('');
    setCitations([]);
    setSkills([]);
    setEvidenceMissing(false);
    setDraft('');
    setMessages(prev => [...prev, {role: 'user', body: text}]);
    setQuestion('');
    const abort = new AbortController();
    controller.current = abort;
    try {
      const response = await fetch(`/api/v1/chat/sessions/${sessionID}/messages`, {
        method: 'POST', credentials: 'same-origin',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({question: text}), signal: abort.signal,
      });
      if (!response.ok || !response.body) {
        setError(response.status === 404 ? '会话不存在或已不属于当前账号。' : '回答服务暂时不可用，请稍后重试。');
        setStreaming(false);
        return;
      }
      let answer = '';
      const parser = createSSEParser(event => {
        if (event.type === 'meta' && event.meta) {
          setCitations(event.meta.citations ?? []);
          setSkills(event.meta.skills ?? []);
          setEvidenceMissing(Boolean(event.meta.evidence_missing));
        } else if (event.type === 'delta') {
          answer += event.delta;
          setDraft(answer);
        } else if (event.type === 'error') {
          setError(event.error || '回答中断，请重试。');
        }
      });
      const reader = response.body.getReader();
      while (true) {
        const {done, value} = await reader.read();
        if (done) break;
        parser.push(value);
      }
      parser.flush();
      if (answer) setMessages(prev => [...prev, {role: 'assistant', body: answer}]);
    } catch (streamError) {
      if (streamError?.name !== 'AbortError') setError('流式连接中断，请重试。');
    } finally {
      setStreaming(false);
      controller.current = null;
    }
  }

  return h('div', {className: 'chat-page'},
    h(StudentNav, {active: 'chat'}),
    h('main', {className: 'chat-main'},
      h('h1', null, '解题助手'),
      h('p', {className: 'chat-lead'}, '回答前会先检索你可见的资料，引用按编号列在回答上方；资料不足时明确说明，不编造依据。'),
      h('section', {className: 'chat-sessions', 'aria-label': '我的会话'},
        h('button', {type: 'button', onClick: createSession}, '新建会话'),
        h('ul', null, sessions.map(session => h('li', {key: session.id},
          h('button', {type: 'button', className: session.id === sessionID ? 'active' : undefined, onClick: () => openSession(session.id)}, session.title))))),
      sessionID ? h('section', {className: 'chat-thread', 'aria-label': '对话'},
        h('p', {className: 'chat-context'}, `会话 ${sessionID}`),
        skills.length ? h('p', {className: 'chat-skills'}, `本次使用的技能：${skills.join('、')}`) : null,
        citations.length ? h('ol', {className: 'chat-citations'}, ...citations.map(citation =>
          h('li', {key: citation.chunk_id},
            h('strong', null, `[${citation.ordinal}] ${citation.title}`),
            citation.heading_path ? h('span', null, ` · ${citation.heading_path}`) : null,
            h('p', null, citation.excerpt)))) : null,
        evidenceMissing ? h('p', {role: 'status'}, '本次没有检索到可引用资料，助手没有作答。') : null,
        ...messages.map((message, index) => h('article', {key: `${message.role}-${index}`, className: `chat-message ${message.role}`},
          h('h2', null, message.role === 'user' ? '我' : '助手'), h('p', null, message.body))),
        draft ? h('article', {className: 'chat-message assistant streaming'}, h('h2', null, '助手'), h('p', null, draft)) : null,
      ) : h('p', {className: 'chat-empty'}, '先新建或打开一个会话。'),
      h('form', {className: 'chat-form', onSubmit: send},
        h('label', null, '提问', h('textarea', {
          value: question, maxLength: 400, rows: 3, disabled: !sessionID || streaming,
          onChange: event => setQuestion(event.target.value),
          placeholder: '例如：我的成绩排名刚过 20%，还有哪些材料需要提前准备？',
        })),
        h('button', {type: 'submit', disabled: !sessionID || streaming || !question.trim()}, streaming ? '正在回答…' : '发送')),
      error ? h('p', {role: 'alert', className: 'chat-error'}, error) : null,
    ));
}
