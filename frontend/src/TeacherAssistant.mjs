import {TeacherNav} from './TeacherNav.mjs';
import {goHome, goLogin} from './auth.mjs';
import React, {useEffect, useState} from 'react';

const h = React.createElement;

async function request(path, options = {}) {
  const response = await fetch(path, {credentials: 'same-origin', ...options});
  const body = await response.json().catch(() => null);
  return {status: response.status, body};
}

const emptySkill = {name: '解题引导', category: 'guidance', description: '只引导思路，不直接给最终答案', body: ''};
const emptyServer = {name: '', base_url: 'http://mcp-tools:8090'};
const TOOL_REF = /^[a-z0-9_]+@[a-z0-9][a-z0-9-]{0,63}$/;

function serverLine(item) {
  const tools = (item.tools ?? []).map(tool => `${tool.name}（${tool.description}）`).join('；') || '无';
  return h('li', {key: item.id, className: item.connected ? 'active' : 'inactive'},
    h('div', null, `${item.name} · ${item.base_url} · ${item.connected ? '已连接' : '未连接'} · 令牌${item.has_token ? '已配置' : '未配置'}`),
    h('div', {className: 'assistant-hint'}, item.connected ? `工具：${tools}` : '未连接时该服务器的工具不可被技能引用，也不可被调用。'),
    h('div', {className: 'assistant-actions'},
      item.connected
        ? h('button', {type: 'button', onClick: item.onDisconnect}, '断开')
        : h('button', {type: 'button', onClick: item.onConnect}, '连接'),
      h('button', {type: 'button', onClick: item.onRemove}, '删除')));
}

export function TeacherAssistant() {
  const [prompt, setPrompt] = useState('');
  const [promptVersion, setPromptVersion] = useState(0);
  const [promptState, setPromptState] = useState('loading');
  const [skills, setSkills] = useState([]);
  const [skill, setSkill] = useState({...emptySkill});
  const [toolsText, setToolsText] = useState('knowledge_search');
  const [servers, setServers] = useState([]);
  const [calls, setCalls] = useState([]);
  const [server, setServer] = useState({...emptyServer});
  const [notice, setNotice] = useState('');
  const [error, setError] = useState('');

  useEffect(() => {
    request('/api/v1/teacher/assistant/prompt').then(({status, body}) => {
      if (status !== 200 || body?.code !== 'OK') {
        if (status === 401) { goLogin(); return; }
        if (status === 403) { goHome('student'); return; }
        setPromptState('error');
        return;
      }
      if (body.data?.prompt) {
        setPrompt(body.data.prompt.body);
        setPromptVersion(body.data.prompt.version);
      }
      setPromptState('ready');
    });
    request('/api/v1/teacher/assistant/skills').then(({status, body}) => {
      if (status === 200 && body?.code === 'OK') setSkills(body.data?.items ?? []);
    });
    loadServers();
    loadCalls();
  }, []);

  function loadServers() {
    request('/api/v1/teacher/mcp/servers').then(({status, body}) => {
      if (status === 200 && body?.code === 'OK') setServers(body.data?.items ?? []);
    });
  }

  function loadCalls() {
    request('/api/v1/teacher/mcp/calls').then(({status, body}) => {
      if (status === 200 && body?.code === 'OK') setCalls(body.data?.items ?? []);
    });
  }

  async function savePrompt(event) {
    event.preventDefault();
    setError('');
    const {status, body} = await request('/api/v1/teacher/assistant/prompt', {
      method: 'PUT', headers: {'Content-Type': 'application/json'}, body: JSON.stringify({body: prompt.trim()}),
    });
    if (status !== 200 || body?.code !== 'OK') {
      setError(status === 403 ? '只有教师可以修改提示词。' : '保存失败，请稍后重试。');
      return;
    }
    setPromptVersion(body.data.version);
    setNotice(`提示词已保存为第 ${body.data.version} 版，学生下一次提问即生效。`);
  }

  async function saveSkill(event) {
    event.preventDefault();
    setError('');
    const tools = toolsText.split(',').map(item => item.trim()).filter(Boolean);
    if (tools.some(item => !TOOL_REF.test(item) && item !== 'knowledge_search')) {
      setError('工具引用要写成「工具名@服务器名」，外部服务器需已连接。');
      return;
    }
    const {status, body} = await request('/api/v1/teacher/assistant/skills', {
      method: 'POST', headers: {'Content-Type': 'application/json'},
      body: JSON.stringify({...skill, tools}),
    });
    if (status !== 201 || body?.code !== 'OK') {
      setError(status === 403 ? '只有教师可以保存技能。' : '技能保存失败：请检查名称、内容与工具引用（未连接服务器的工具不可引用）。');
      return;
    }
    setSkills(prev => [body.data, ...prev.filter(item => item.name !== body.data.name)]);
    setSkill({...emptySkill});
    setNotice(`技能「${body.data.name}」已保存为第 ${body.data.version} 版。`);
  }

  async function registerServer(event) {
    event.preventDefault();
    setError('');
    const {status, body} = await request('/api/v1/teacher/mcp/servers', {
      method: 'POST', headers: {'Content-Type': 'application/json'}, body: JSON.stringify(server),
    });
    if (status !== 201 || body?.code !== 'OK') {
      setError(status === 403 ? '只有教师可以登记工具服务。' : '登记失败：名称只能用小写字母、数字与连字符，地址需为 http 或 https URL。');
      return;
    }
    setServers(prev => [...prev, body.data]);
    setServer({...emptyServer});
    setNotice('工具服务已登记；令牌只保存在服务端，页面不会显示明文。');
  }

  async function serverAction(id, action, okText) {
    setError('');
    const {status, body} = await request(`/api/v1/teacher/mcp/servers/${id}/${action}`, {method: 'POST'});
    if (status !== 200 || body?.code !== 'OK') {
      setError(action === 'connect' ? '连接失败：握手或工具发现未通过，服务仍为未连接。' : '操作失败，请稍后重试。');
      return;
    }
    setServers(prev => prev.map(item => (item.id === id ? body.data : item)));
    if (action === 'connect') loadCalls();
    setNotice(okText);
  }

  async function removeServer(id) {
    setError('');
    const {status} = await request(`/api/v1/teacher/mcp/servers/${id}`, {method: 'DELETE'});
    if (status !== 200) {
      setError('删除失败，请稍后重试。');
      return;
    }
    setServers(prev => prev.filter(item => item.id !== id));
    setNotice('已删除该工具服务；此后不会再有它的调用记录。');
  }

  const serverItems = servers.map(item => serverLine({
    ...item,
    onConnect: () => serverAction(item.id, 'connect', `已连接「${item.name}」并发现工具。`),
    onDisconnect: () => serverAction(item.id, 'disconnect', `已断开「${item.name}」，工具清单已清空。`),
    onRemove: () => removeServer(item.id),
  }));

  const callItems = calls.slice(0, 10).map(item => h('li', {key: item.id},
    `${item.created_at} · ${item.tool_name}@${item.server_name} · ${item.status} · 第 ${item.turn} 轮 · ${item.session_id}`));

  const promptForm = h('form', {className: 'assistant-form', onSubmit: savePrompt},
    h('label', null, `系统提示词${promptVersion ? `（当前第 ${promptVersion} 版）` : ''}`,
      h('textarea', {rows: 6, value: prompt, maxLength: 4000, onChange: event => setPrompt(event.target.value)})),
    h('button', {type: 'submit', disabled: !prompt.trim()}, '保存提示词'));

  const skillForm = h('form', {className: 'assistant-form', onSubmit: saveSkill},
    h('h2', null, '技能'),
    h('label', null, '名称', h('input', {value: skill.name, maxLength: 64, onChange: event => setSkill(prev => ({...prev, name: event.target.value}))})),
    h('label', null, '类别', h('select', {value: skill.category, onChange: event => setSkill(prev => ({...prev, category: event.target.value}))},
      h('option', {value: 'guidance'}, '解题引导（只引导不给答案）'),
      h('option', {value: 'grading'}, '批改说明'),
      h('option', {value: 'explanation'}, '错题讲解'))),
    h('label', null, '适用说明', h('input', {value: skill.description, onChange: event => setSkill(prev => ({...prev, description: event.target.value}))})),
    h('label', null, '技能内容', h('textarea', {rows: 4, value: skill.body, maxLength: 4000, onChange: event => setSkill(prev => ({...prev, body: event.target.value}))})),
    h('label', null, '工具引用（逗号分隔）', h('input', {value: toolsText, placeholder: 'knowledge_search, formula_hint@campus-tools', onChange: event => setToolsText(event.target.value)})),
    h('p', {className: 'assistant-hint'}, '内置 knowledge_search 随时可用；外部工具必须写成「工具名@服务器名」，且服务器已连接。'),
    h('button', {type: 'submit', disabled: !skill.name.trim() || !skill.body.trim()}, '保存技能'));

  const serverForm = h('form', {className: 'assistant-form', onSubmit: registerServer},
    h('label', null, '服务名称（小写字母/数字/连字符）', h('input', {value: server.name, maxLength: 64, onChange: event => setServer(prev => ({...prev, name: event.target.value}))})),
    h('label', null, 'Base URL', h('input', {value: server.base_url, onChange: event => setServer(prev => ({...prev, base_url: event.target.value}))})),
    h('button', {type: 'submit', disabled: !server.name.trim() || !server.base_url.trim()}, '登记服务'));

  return h('div', {className: 'assistant-page'},
    h('main', {className: 'assistant-main'},
      h('h1', null, '助手配置'),
      h(TeacherNav,{active:'/teacher-assistant'}),
      h('p', {className: 'assistant-lead'}, '提示词与技能按版本保存，学生提问时使用最新版本；「解题引导」类技能只引导思路，不直接给最终答案。'),
      notice ? h('p', {role: 'status', className: 'assistant-notice'}, notice) : null,
      error ? h('p', {role: 'alert', className: 'assistant-error'}, error) : null,
      promptState === 'ready' ? promptForm : h('p', {className: 'assistant-hint'}, promptState === 'forbidden' ? '当前账号不是教师，无法配置助手。' : '提示词读取失败，请稍后刷新。'),
      skillForm,
      h('section', {className: 'assistant-skills', 'aria-label': '已有技能'},
        h('h2', null, '已有技能'),
        skills.length
          ? h('ul', null, skills.map(item => h('li', {key: item.id, className: item.active ? 'active' : 'inactive'},
              `${item.name} · ${item.category === 'guidance' ? '解题引导' : item.category} · 第 ${item.version} 版`)))
          : h('p', null, '还没有技能，先保存一条「解题引导」。')),
      h('section', {className: 'assistant-skills', 'aria-label': '工具服务'},
        h('h2', null, '工具服务（MCP）'),
        h('p', {className: 'assistant-hint'}, '登记只保存名称与地址，令牌在服务端加密保存；连接 = 握手 + 工具发现，两步都成功才会替换工具清单。'),
        serverItems.length ? h('ul', null, serverItems) : h('p', null, '还没有工具服务，先登记一个（课程服务地址 http://mcp-tools:8090）。'),
        serverForm),
      h('section', {className: 'assistant-skills', 'aria-label': '工具调用记录'},
        h('h2', null, '最近工具调用'),
        callItems.length ? h('ul', null, callItems) : h('p', null, '还没有调用记录；学生对话触发工具后会先记事件、再流式回正文。'))));
}
