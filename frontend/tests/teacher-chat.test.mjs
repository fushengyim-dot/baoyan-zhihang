import { test } from 'node:test';
import assert from 'node:assert/strict';
import React, { act } from 'react';
import TestRenderer from 'react-test-renderer';
import { TeacherChat } from '../src/TeacherChat.mjs';

globalThis.IS_REACT_ACT_ENVIRONMENT = true;
const response = (data, status = 200) => ({ status, ok: status >= 200 && status < 300, json: async () => ({ code: status < 300 ? 'OK' : 'X', data }) });
const tick = () => new Promise((resolve) => setTimeout(resolve, 0));
const text = (view) => JSON.stringify(view.toJSON());
const button = (root, label) => root.findAllByType('button').find((node) => node.children.includes(label));
const form = (root) => root.findByType('form');
const event = { preventDefault() {} };

function sseResponse(frames) {
  const encoder = new TextEncoder();
  return {
    ok: true,
    status: 200,
    body: new ReadableStream({
      start(controller) {
        for (const frame of frames) controller.enqueue(encoder.encode(`data: ${JSON.stringify(frame)}\n\n`));
        controller.close();
      },
    }),
  };
}

test('未登录时提示前往统一登录页，且不建会话', async () => {
  const calls = [];
  globalThis.fetch = async (path) => { calls.push(path); return response(null, 401); };
  let view;
  await act(async () => { view = TestRenderer.create(React.createElement(TeacherChat)); await tick(); });
  assert.match(text(view), /正在前往登录/);
  assert.equal(calls.filter((path) => path === '/api/v1/chat/sessions').length, 0);
  await act(async () => view.unmount());
});

test('教师提问后渲染引用、技能与工具调用结果', async () => {
  globalThis.fetch = async (path, options = {}) => {
    if (path === '/api/v1/accounts/me') return response({ username: 'teacher', role: 'teacher' });
    if (path === '/api/v1/chat/sessions' && (options.method ?? 'GET') === 'GET') return response({ items: [] });
    if (path === '/api/v1/chat/sessions' && options.method === 'POST') return response({ id: 's-1', title: '教师对话' }, 201);
    if (path === '/api/v1/chat/sessions/s-1/messages' && options.method === 'POST') {
      return sseResponse([
        { type: 'meta', meta: { citations: [{ chunk_id: 'c1', ordinal: 1, title: '推免政策汇编', excerpt: '成绩排名前 20% 需提交…' }], skills: ['志愿梯度引导'], tools: [{ tool: 'knowledge_search', status: 'success', detail: '1 条引用' }] } },
        { type: 'delta', delta: '按政策，' },
        { type: 'delta', delta: '还需要提交排名证明。' },
        { type: 'done' },
      ]);
    }
    if (path === '/api/v1/knowledge/chunks/c1') return response({ body: '成绩排名前 20% 需提交排名证明原件。' });
    throw new Error('unexpected ' + path);
  };
  let view;
  await act(async () => { view = TestRenderer.create(React.createElement(TeacherChat)); await tick(); });
  await act(async () => { button(view.root, '新建会话').props.onClick(); await tick(); });
  await act(async () => {
    view.root.findByType('textarea').props.onChange({ target: { value: '还需要准备什么材料？' } });
  });
  await act(async () => { form(view.root).props.onSubmit(event); await tick(); await tick(); });

  const rendered = text(view);
  assert.match(rendered, /还需要提交排名证明/);
  assert.match(rendered, /本次使用的技能：志愿梯度引导/);
  assert.match(rendered, /knowledge_search.*成功/);
  assert.match(rendered, /推免政策汇编/);

  await act(async () => { button(view.root, '[1] 推免政策汇编').props.onClick(); await tick(); });
  assert.match(text(view), /排名证明原件/);
  await act(async () => view.unmount());
});
