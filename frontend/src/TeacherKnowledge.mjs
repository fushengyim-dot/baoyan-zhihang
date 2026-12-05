import React, { useEffect, useRef, useState } from 'react';
import { TeacherNav } from './TeacherNav.mjs';
import { LoginRequired, TeacherAccount } from './TeacherLogin.mjs';
import {goHome} from './auth.mjs';

const h = React.createElement;
const docsAPI = '/api/v1/teacher-information/documents';
const statusLabel = { pending: '待审核', reviewed: '已审核', published: '已发布', withdrawn: '已撤回' };
const statusHint = {
  pending: '已提取文字，还没有人核对', reviewed: '正文核对过，可以发布', published: '已切分入知识库，对话与检索都能引用', withdrawn: '已从检索里撤下',
};

async function request(path) {
  const response = await fetch(path, { credentials: 'same-origin' });
  const body = await response.json().catch(() => null);
  return { status: response.status, body };
}

export function TeacherKnowledge() {
  const [account, setAccount] = useState(null);
  const [loading, setLoading] = useState(true);
  const [authError, setAuthError] = useState('');
  const [items, setItems] = useState([]);
  const [filter, setFilter] = useState('all');
  const [query, setQuery] = useState('');
  const [results, setResults] = useState(null);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const [busy, setBusy] = useState(false);
  const alive = useRef(true);

  async function loadAccount() {
    setLoading(true); setAuthError('');
    const { status, body } = await request('/api/v1/accounts/me');
    if (status === 200 && body?.code === 'OK') {
      if (body.data.role !== 'teacher') { goHome(body.data.role); setLoading(false); return; }
      setAccount(body.data);
    }
    else { setAccount(null); if (status !== 401) setAuthError('登录服务暂时不可用，请稍后重试。'); }
    setLoading(false);
  }

  async function loadItems() {
    setError('');
    const { status, body } = await request(docsAPI);
    if (!alive.current) return;
    if (status === 200 && body?.code === 'OK') setItems(body.data?.items ?? []);
    else setError(status === 403 ? '知识库仅对教师开放。' : '清单加载失败，请稍后重试。');
  }

  useEffect(() => { alive.current = true; void loadAccount(); return () => { alive.current = false; }; }, []);
  useEffect(() => { if (account?.role === 'teacher') void loadItems(); }, [account]);

  async function search(event) {
    event?.preventDefault?.();
    const text = query.trim();
    if (!text) return;
    setBusy(true); setError('');
    const { status, body } = await request(`/api/v1/published-documents?q=${encodeURIComponent(text)}`);
    setBusy(false);
    if (status === 200 && body?.code === 'OK') setResults(body.data ?? []);
    else if (status === 400) setError('检索词需要 1–100 个字。');
    else setError('检索失败，请稍后重试。');
  }

  async function withdraw(item) {
    setBusy(true); setError(''); setNotice('');
    try {
      const response = await fetch(`${docsAPI}/${encodeURIComponent(item.id)}/withdraw`, {
        method: 'POST', credentials: 'same-origin',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ version: item.version }),
      });
      const body = await response.json().catch(() => null);
      if (response.status === 200 && body?.code === 'OK') {
        setNotice(`已撤回《${item.title}》，检索与对话不再引用。`);
        await loadItems();
      } else if (response.status === 409) setError('资料状态已变化，请刷新后再操作。');
      else setError('撤回失败，请稍后重试。');
    } finally {
      setBusy(false);
    }
  }

  const visible = filter === 'all' ? items : items.filter((item) => item.status === filter);
  const counts = items.reduce((acc, item) => { acc[item.status] = (acc[item.status] ?? 0) + 1; return acc; }, {});
  const published = items.filter((item) => item.status === 'published');

  return h('main', { className: 'teacher-documents teacher-knowledge' },
    h('header', { className: 'portal-header' },
      h('div', null,
        h('p', { className: 'portal-kicker' }, '教师工作区'),
        h('h1', null, '知识库'),
        h('p', null, '这里回答“我到底有哪些资料、进了库没有、切了多少块”。发布后的资料会被切成 1200 字的块，对话与检索引用都来自这些块。')),
      h(TeacherNav, { active: '/teacher-knowledge' })),
    loading ? h('p', { role: 'status' }, '正在检查登录状态…')
      : authError ? h('section', null, h('p', { role: 'alert' }, authError), h('button', { onClick: () => void loadAccount() }, '重新检查登录'))
        : !account ? h(LoginRequired, { note: '知识库清单只对教师账号开放。' })
          : account.role !== 'teacher' ? h('p', { role: 'alert' }, '该页面仅限教师使用。')
            : h(React.Fragment, null,
              h(TeacherAccount, { username: account.username, role: account.role, onSignedOut: () => { setItems([]); void loadAccount(); } }),
              h('section', { className: 'knowledge-summary', 'aria-label': '入库概览' },
                h('p', null, `共 ${items.length} 份资料：待审核 ${counts.pending ?? 0}、已审核 ${counts.reviewed ?? 0}、已发布 ${counts.published ?? 0}、已撤回 ${counts.withdrawn ?? 0}`),
                h('p', { className: 'meta' }, `已发布 ${published.length} 份，合计 ${published.reduce((sum, item) => sum + (item.chunks || 0), 0)} 个知识块；对话回答里的 [1][2] 就是这些块。`),
                h('a', { className: 'text-button', href: '/teacher-documents' }, '去上传或核对资料 →')),
              h('section', { 'aria-label': '资料清单' },
                h('div', { className: 'knowledge-filters' },
                  ...[['all', '全部'], ['pending', '待审核'], ['reviewed', '已审核'], ['published', '已发布'], ['withdrawn', '已撤回']]
                    .map(([key, label]) => h('button', {
                      key, type: 'button', className: filter === key ? 'active' : undefined,
                      onClick: () => setFilter(key),
                    }, label))),
                visible.length ? h('table', { className: 'knowledge-table' },
                  h('thead', null, h('tr', null,
                    ...['资料', '格式', '来源机构', '状态', '知识块', '字数', '提交时间', '操作'].map((label) => h('th', { key: label }, label)))),
                  h('tbody', null, ...visible.map((item) => h('tr', { key: item.id },
                    h('td', null, h('strong', null, item.title), h('br'), h('span', { className: 'meta' }, item.file_name)),
                    h('td', null, item.format),
                    h('td', null, item.institution || '—'),
                    h('td', null, h('span', { className: `knowledge-status ${item.status}` }, statusLabel[item.status] ?? item.status),
                      h('br'), h('span', { className: 'meta' }, statusHint[item.status] ?? '')),
                    h('td', null, item.chunks),
                    h('td', null, item.chars),
                    h('td', null, item.submitted_at),
                    h('td', null,
                      item.status === 'published'
                        ? h('button', { type: 'button', className: 'secondary-button', disabled: busy, onClick: () => void withdraw(item) }, '撤回')
                        : h('a', { className: 'text-button', href: '/teacher-documents' }, '去处理'))))))
                  : h('p', null, '这个状态下还没有资料。')),
              h('section', { 'aria-label': '按关键词查已发布内容' },
                h('h2', null, '查一下库里有什么'),
                h('form', { className: 'knowledge-search-form', onSubmit: search },
                  h('label', null, '关键词', h('input', {
                    type: 'search', value: query, maxLength: 100,
                    onChange: (event) => setQuery(event.target.value), placeholder: '例如：成绩排名',
                  })),
                  h('button', { type: 'submit', disabled: busy || !query.trim() }, busy ? '检索中…' : '检索已发布内容')),
                results === null ? null
                  : results.length === 0 ? h('p', null, '没有命中；换个词，或先在资料入库里发布资料。')
                    : h('ul', { className: 'knowledge-hits' }, ...results.map((hit) =>
                      h('li', { key: `${hit.id}-${hit.ordinal}` },
                        h('strong', null, `${hit.title} · 第 ${hit.ordinal + 1} 块`),
                        h('p', null, hit.text))))),
              error ? h('p', { role: 'alert' }, error) : null,
              notice ? h('p', { role: 'status' }, notice) : null));
}
