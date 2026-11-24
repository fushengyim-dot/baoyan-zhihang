import React, {useMemo, useState} from 'react';
import {StudentNav} from './StudentNav.mjs';

const h = React.createElement;
const modeOptions = [
  ['hybrid', '混合检索', '关键词与语义结果合并，默认模式'],
  ['keyword', '关键词检索', '只用本地全文索引，提问文本不出本机'],
  ['vector', '语义检索', '只用向量相似度，能命中不同措辞的同一件事'],
];

const externalNotice =
  '语义或混合检索时，你输入的检索问句会发送到课程提供的向量服务换算成向量；问句原文不落库、不写操作记录，也不会连同你的档案内容一起发送。只想在本机检索时请切换到关键词模式。';

async function postSearch({query, mode, topK}, signal) {
  const response = await fetch('/api/v1/knowledge/search', {
    method: 'POST',
    credentials: 'same-origin',
    headers: {'Content-Type': 'application/json'},
    body: JSON.stringify({query, mode, top_k: topK}),
    signal,
  });
  let body = null;
  try {
    body = await response.json();
  } catch {
    body = null;
  }
  return {status: response.status, body};
}

function errorText(result) {
  const code = result.body?.code;
  if (result.status === 401 || result.status === 403 && code === 'UNAUTHORIZED') {
    return '请先用学生账号登录，再使用资料检索。';
  }
  if (code === 'VECTOR_DISABLED') {
    return '向量检索当前未启用，已保留关键词模式可用；请切换到关键词检索。';
  }
  if (result.status === 503 || code === 'DEPENDENCY_UNAVAILABLE') {
    return '向量服务暂时不可用，本次没有返回任何结果，也没有生成替代分数；可稍后重试或改用关键词检索。';
  }
  return '检索请求未成功，请稍后重试。';
}

export function KnowledgeSearch() {
  const [mode, setMode] = useState('hybrid');
  const [query, setQuery] = useState('');
  const [topK, setTopK] = useState(4);
  const [phase, setPhase] = useState('idle');
  const [result, setResult] = useState(null);
  const [detail, setDetail] = useState(null);
  const [detailState, setDetailState] = useState('idle');

  const trimmed = query.trim();
  const canSubmit = trimmed.length > 0 && trimmed.length <= 200 && phase !== 'searching';
  const notice = useMemo(() => (mode === 'keyword' ? '当前为关键词模式，检索问句只在本机全文索引中使用，不会外发。' : externalNotice), [mode]);

  async function submit(event) {
    event?.preventDefault?.();
    if (!canSubmit) return;
    setPhase('searching');
    setDetail(null);
    try {
      const response = await postSearch({query: trimmed, mode, topK}, AbortSignal.timeout(8000));
      if (response.status >= 200 && response.status < 300 && response.body?.code === 'OK') {
        const citations = response.body.data?.citations ?? [];
        setResult({citations});
        setPhase(citations.length ? 'ready' : 'empty');
        return;
      }
      setResult({error: errorText(response)});
      setPhase('error');
    } catch {
      setResult({error: '检索请求超时或网络不可达，请稍后重试。'});
      setPhase('error');
    }
  }

  async function openChunk(chunkID) {
    setDetailState('loading');
    try {
      const response = await fetch(`/api/v1/knowledge/chunks/${encodeURIComponent(chunkID)}`, {
        credentials: 'same-origin',
        signal: AbortSignal.timeout(5000),
      });
      const body = await response.json();
      if (!response.ok || body.code !== 'OK') throw new Error('chunk unavailable');
      setDetail(body.data);
      setDetailState('ready');
    } catch {
      setDetail(null);
      setDetailState('error');
    }
  }

  const results = phase === 'ready' ? h('ol', {className: 'knowledge-results'}, ...result.citations.map(citation =>
    h('li', {key: citation.chunk_id, className: 'knowledge-hit'},
      h('p', {className: 'knowledge-hit-head'},
        h('strong', null, `[${citation.ordinal}] ${citation.title}`),
        citation.heading_path ? h('span', {className: 'knowledge-path'}, citation.heading_path) : null),
      h('p', null, citation.excerpt),
      h('p', {className: 'knowledge-meta'},
        `片段 ${citation.sequence} · 相似度 ${citation.score.toFixed(3)} · 来源：${citation.retrievers.join(' / ')}`),
      h('button', {type: 'button', onClick: () => openChunk(citation.chunk_id)}, '查看原文片段'))))
    : phase === 'empty' ? h('p', {role: 'status'}, '没有检索到可引用的资料片段，本次不给出来源列表。')
      : phase === 'error' ? h('p', {role: 'alert'}, result?.error)
        : phase === 'searching' ? h('p', {role: 'status'}, '正在检索…')
          : h('p', null, '输入一句话问题，系统会返回带编号、可点开原文的资料片段。');

  const chunkDetail = detailState === 'ready' && detail
    ? h('section', {className: 'knowledge-detail', 'aria-label': '原文片段'},
      h('p', {className: 'knowledge-detail-head'}, `${detail.document_title} · ${detail.heading_path || '未分节'} · 片段 ${detail.sequence}`),
      h('pre', null, detail.body))
    : detailState === 'error' ? h('p', {role: 'alert'}, '原文片段读取失败，请稍后重试。')
      : detailState === 'loading' ? h('p', {role: 'status'}, '正在读取原文片段…') : null;

  return h('div', {className: 'knowledge-page'},
    h(StudentNav, {active: 'knowledge'}),
    h('main', {className: 'knowledge-main'},
      h('h1', null, '可追溯资料检索'),
      h('p', {className: 'knowledge-lead'}, '检索已发布的公开资料与本人资料片段，结果按编号列出出处，点开可核对原文。'),
      h('form', {className: 'knowledge-form', onSubmit: submit},
        h('label', null, '检索问句',
          h('input', {
            type: 'search', value: query, maxLength: 200,
            placeholder: '例如：学院一般什么时间组织线上面试',
            onChange: event => setQuery(event.target.value),
          })),
        h('fieldset', {className: 'knowledge-modes'},
          h('legend', null, '检索模式'),
          ...modeOptions.map(([id, label, hint]) => h('label', {key: id, className: 'knowledge-mode'},
            h('input', {
              type: 'radio', name: 'knowledge-mode', value: id, checked: mode === id,
              onChange: () => setMode(id),
            }),
            h('span', null, label),
            h('small', null, hint))),
          h('p', {className: 'knowledge-mode-note'},
            mode === 'hybrid' ? '默认混合模式：关键词与语义结果用倒数排名融合，同一片段只出现一次。' : ''),
        ),
        h('label', null, '返回条数',
          h('input', {
            type: 'number', min: 1, max: 20, value: topK,
            onChange: event => setTopK(Math.min(20, Math.max(1, Number(event.target.value) || 1))),
          })),
        h('button', {type: 'submit', disabled: !canSubmit}, '检索'),
      ),
      h('aside', {className: 'knowledge-notice', 'aria-label': '检索隐私说明'}, h('p', null, notice)),
      results,
      chunkDetail,
    ));
}
