import React, {useEffect, useState} from 'react';

const h = React.createElement;

async function request(path, options = {}) {
  const response = await fetch(path, {credentials: 'same-origin', ...options});
  const body = await response.json().catch(() => null);
  return {status: response.status, body};
}

const emptySkill = {name: '解题引导', category: 'guidance', description: '只引导思路，不直接给最终答案', body: '', tools: ['knowledge_search']};

export function TeacherAssistant() {
  const [prompt, setPrompt] = useState('');
  const [promptVersion, setPromptVersion] = useState(0);
  const [promptState, setPromptState] = useState('loading');
  const [skills, setSkills] = useState([]);
  const [skill, setSkill] = useState({...emptySkill});
  const [notice, setNotice] = useState('');
  const [error, setError] = useState('');

  useEffect(() => {
    request('/api/v1/teacher/assistant/prompt').then(({status, body}) => {
      if (status !== 200 || body?.code !== 'OK') {
        setPromptState(status === 403 ? 'forbidden' : 'error');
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
  }, []);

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
    const {status, body} = await request('/api/v1/teacher/assistant/skills', {
      method: 'POST', headers: {'Content-Type': 'application/json'},
      body: JSON.stringify({...skill, tools: skill.tools}),
    });
    if (status !== 201 || body?.code !== 'OK') {
      setError(status === 403 ? '只有教师可以保存技能。' : '技能保存失败，请检查名称与内容。');
      return;
    }
    setSkills(prev => [body.data, ...prev.filter(item => item.name !== body.data.name)]);
    setSkill({...emptySkill, body: ''});
    setNotice(`技能「${body.data.name}」已保存为第 ${body.data.version} 版。`);
  }

  return h('div', {className: 'assistant-page'},
    h('main', {className: 'assistant-main'},
      h('h1', null, '助手配置'),
      h('p', {className: 'assistant-lead'}, '提示词与技能按版本保存，学生提问时使用最新版本；「解题引导」类技能只引导思路，不直接给最终答案。'),
      notice ? h('p', {role: 'status', className: 'assistant-notice'}, notice) : null,
      error ? h('p', {role: 'alert', className: 'assistant-error'}, error) : null,
      h('form', {className: 'assistant-form', onSubmit: savePrompt},
        h('label', null, `系统提示词${promptVersion ? `（当前第 ${promptVersion} 版）` : ''}`,
          h('textarea', {rows: 6, value: prompt, onChange: event => setPrompt(event.target.value), maxLength: 4000})),
        h('button', {type: 'submit', disabled: !prompt.trim()}, '保存提示词')),
      h('form', {className: 'assistant-form', onSubmit: saveSkill},
        h('h2', null, '技能'),
        h('label', null, '名称', h('input', {value: skill.name, maxLength: 64, onChange: event => setSkill(prev => ({...prev, name: event.target.value}))})),
        h('label', null, '类别', h('select', {value: skill.category, onChange: event => setSkill(prev => ({...prev, category: event.target.value}))},
          h('option', {value: 'guidance'}, '解题引导（只引导不给答案）'),
          h('option', {value: 'grading'}, '批改说明'),
          h('option', {value: 'explanation'}, '错题讲解'))),
        h('label', null, '适用说明', h('input', {value: skill.description, onChange: event => setSkill(prev => ({...prev, description: event.target.value}))})),
        h('label', null, '技能内容', h('textarea', {rows: 4, value: skill.body, maxLength: 4000, onChange: event => setSkill(prev => ({...prev, body: event.target.value}))})),
        h('p', {className: 'assistant-hint'}, '工具：knowledge_search（内置知识库检索）'),
        h('button', {type: 'submit', disabled: !skill.name.trim() || !skill.body.trim()}, '保存技能')),
      h('section', {className: 'assistant-skills', 'aria-label': '已有技能'},
        h('h2', null, '已有技能'),
        skills.length ? h('ul', null, skills.map(item => h('li', {key: item.id, className: item.active ? 'active' : 'inactive'},
          `${item.name} · ${item.category === 'guidance' ? '解题引导' : item.category} · 第 ${item.version} 版`))) : h('p', null, '还没有技能，先保存一条「解题引导」。')),
    ));
}
