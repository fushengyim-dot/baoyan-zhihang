import { test } from 'node:test';
import assert from 'node:assert/strict';
import React, { act } from 'react';
import TestRenderer from 'react-test-renderer';
import { TeacherKnowledge } from '../src/TeacherKnowledge.mjs';

globalThis.IS_REACT_ACT_ENVIRONMENT = true;
const response = (data, status = 200) => ({ status, ok: status >= 200 && status < 300, json: async () => ({ code: status < 300 ? 'OK' : 'X', data }) });
const tick = () => new Promise((resolve) => setTimeout(resolve, 0));
const text = (view) => JSON.stringify(view.toJSON());
const button = (root, label) => root.findAllByType('button').find((node) => node.children.includes(label));

const items = [
  { id: 'doc-1', title: '升学政策汇编', file_name: '2026升学.xlsx', format: 'xlsx', status: 'published', version: 2, institution: '示例大学', official_url: 'https://example.edu/zc', chunks: 7, chars: 8123, submitted_at: '2026-12-05 19:00' },
  { id: 'doc-2', title: '复试流程说明', file_name: '复试.docx', format: 'docx', status: 'pending', version: 0, institution: '', official_url: '', chunks: 0, chars: 640, submitted_at: '2026-12-05 18:30' },
];

test('知识库页区分未登录、学生与教师三种身份', async () => {
  const cases = [[null, 401, '正在前往登录'], [{ username: 's', role: 'student' }, 200, '正在前往登录']];
  for (const [data, status, expected] of cases) {
    globalThis.fetch = async () => response(data, status);
    let view;
    await act(async () => { view = TestRenderer.create(React.createElement(TeacherKnowledge)); await tick(); });
    assert.match(text(view), new RegExp(expected));
    await act(async () => view.unmount());
  }
});

test('教师看到清单、块数与状态，并按状态筛选', async () => {
  globalThis.fetch = async (path) => {
    if (path === '/api/v1/accounts/me') return response({ username: 'teacher', role: 'teacher' });
    if (path === '/api/v1/teacher-information/documents') return response({ items });
    throw new Error('unexpected ' + path);
  };
  let view;
  await act(async () => { view = TestRenderer.create(React.createElement(TeacherKnowledge)); await tick(); });
  const rendered = text(view);
  assert.match(rendered, /升学政策汇编/);
  assert.match(rendered, /共 2 份资料/);
  assert.match(rendered, /合计 7 个知识块/);
  assert.match(rendered, /已发布/);
  assert.match(rendered, /待审核/);

  await act(async () => { button(view.root, '待审核').props.onClick(); });
  assert.doesNotMatch(text(view), /升学政策汇编/);
  assert.match(text(view), /复试流程说明/);
  await act(async () => view.unmount());
});

test('撤回已发布资料后重新拉清单', async () => {
  const calls = [];
  let current = items;
  globalThis.fetch = async (path, options = {}) => {
    calls.push({ path, method: options.method ?? 'GET' });
    if (path === '/api/v1/accounts/me') return response({ username: 'teacher', role: 'teacher' });
    if (path === '/api/v1/teacher-information/documents') return response({ items: current });
    if (path === '/api/v1/teacher-information/documents/doc-1/withdraw') {
      current = [{ ...items[0], status: 'withdrawn', version: 3 }, items[1]];
      return response({ id: 'doc-1', status: 'withdrawn', version: 3 });
    }
    throw new Error('unexpected ' + path);
  };
  let view;
  await act(async () => { view = TestRenderer.create(React.createElement(TeacherKnowledge)); await tick(); });
  await act(async () => { button(view.root, '撤回').props.onClick(); await tick(); });
  const withdraw = calls.find((call) => call.path.endsWith('/withdraw'));
  assert.equal(withdraw.method, 'POST');
  assert.match(text(view), /已撤回/);
  assert.equal(JSON.parse(JSON.stringify(current[0].status)), 'withdrawn');
  await act(async () => view.unmount());
});
