import { test, after } from 'node:test';
import assert from 'node:assert/strict';
import React, { act } from 'react';
import TestRenderer from 'react-test-renderer';
import { LoginPage } from '../src/LoginPage.mjs';

globalThis.IS_REACT_ACT_ENVIRONMENT = true;
const response = (data, status = 200) => ({ status, ok: status >= 200 && status < 300, json: async () => ({ code: status < 300 ? 'OK' : 'X', data }) });
const tick = () => new Promise((resolve) => setTimeout(resolve, 0));
const text = (view) => JSON.stringify(view.toJSON());
const input = (root, label) => root.findAllByType('label').find((x) => x.children[0] === label).findByType('input');
const button = (root, label) => root.findAllByType('button').find((x) => x.children.includes(label));
const submit = (root) => root.findByType('form');
const event = { preventDefault() {} };

let landing = [];
function installWindow(search = '') {
  landing = [];
  globalThis.window = { location: { search, replace: (target) => landing.push(target) } };
}

after(() => {
  delete globalThis.window;
  delete globalThis.fetch;
  delete globalThis.IS_REACT_ACT_ENVIRONMENT;
});

test('两个角色共用一张登录卡，未登录时先展示表单', async () => {
  installWindow();
  globalThis.fetch = async () => response(null, 401);
  let view;
  await act(async () => {
    view = TestRenderer.create(React.createElement(LoginPage));
    await tick();
  });
  assert.match(text(view), /登录/);
  assert.match(text(view), /学生和教师用同一个入口/);
  assert.ok(input(view.root, '账号'));
  assert.ok(button(view.root, '去注册'));
  assert.deepEqual(landing, []);
  await act(async () => view.unmount());
});

test('学生登录后进入学生工作区，而不是停留在来源页', async () => {
  installWindow('?next=%2Fteacher-documents');
  globalThis.fetch = async (path) => (path === '/api/v1/accounts/me' ? response(null, 401) : response({ username: 'demo01', role: 'student' }));
  let view;
  await act(async () => {
    view = TestRenderer.create(React.createElement(LoginPage));
    await tick();
  });
  await act(async () => {
    input(view.root, '账号').props.onChange({ target: { value: 'demo01' } });
    input(view.root, '密码').props.onChange({ target: { value: 'Demo123456789012' } });
  });
  await act(async () => {
    submit(view.root).props.onSubmit(event);
    await tick();
  });
  // 学生不会因为从教师页跳过来就被送回去。
  assert.deepEqual(landing, ['/information']);
  await act(async () => view.unmount());
});

test('教师登录后进入数据后台', async () => {
  installWindow();
  globalThis.fetch = async (path) => (path === '/api/v1/accounts/me' ? response(null, 401) : response({ username: 'demo02', role: 'teacher' }));
  let view;
  await act(async () => {
    view = TestRenderer.create(React.createElement(LoginPage));
    await tick();
  });
  await act(async () => {
    input(view.root, '账号').props.onChange({ target: { value: 'demo02' } });
    input(view.root, '密码').props.onChange({ target: { value: 'Teacher123456789012' } });
  });
  await act(async () => {
    submit(view.root).props.onSubmit(event);
    await tick();
  });
  assert.deepEqual(landing, ['/teacher-dashboard']);
  await act(async () => view.unmount());
});

test('已登录的账号直接进入自己的工作区', async () => {
  installWindow();
  globalThis.fetch = async () => response({ username: 'demo02', role: 'teacher' });
  await act(async () => {
    TestRenderer.create(React.createElement(LoginPage));
    await tick();
  });
  assert.deepEqual(landing, ['/teacher-dashboard']);
});

test('教师从学生页跳来时仍进入数据后台，不会落到学生页面', async () => {
  installWindow('?next=%2Fpositioning');
  globalThis.fetch = async (path) => (path === '/api/v1/accounts/me' ? response(null, 401) : response({ username: 'demo02', role: 'teacher' }));
  let view;
  await act(async () => {
    view = TestRenderer.create(React.createElement(LoginPage));
    await tick();
  });
  assert.doesNotMatch(text(view), /登录后回到 \/positioning/);
  await act(async () => {
    input(view.root, '账号').props.onChange({ target: { value: 'demo02' } });
    input(view.root, '密码').props.onChange({ target: { value: 'Teacher123456789012' } });
  });
  await act(async () => {
    submit(view.root).props.onSubmit(event);
    await tick();
  });
  assert.deepEqual(landing, ['/teacher-dashboard']);
  await act(async () => view.unmount());
});

test('教师从教师页跳来时回到那一页', async () => {
  installWindow('?next=%2Fteacher-knowledge');
  globalThis.fetch = async (path) => (path === '/api/v1/accounts/me' ? response(null, 401) : response({ username: 'demo02', role: 'teacher' }));
  let view;
  await act(async () => {
    view = TestRenderer.create(React.createElement(LoginPage));
    await tick();
  });
  assert.match(text(view), /登录后回到 \/teacher-knowledge/);
  await act(async () => {
    input(view.root, '账号').props.onChange({ target: { value: 'demo02' } });
    input(view.root, '密码').props.onChange({ target: { value: 'Teacher123456789012' } });
  });
  await act(async () => {
    submit(view.root).props.onSubmit(event);
    await tick();
  });
  assert.deepEqual(landing, ['/teacher-knowledge']);
  await act(async () => view.unmount());
});

test('改完密码回到登录页时说明原因', async () => {
  installWindow('?reason=password&next=%2Fteacher-knowledge');
  globalThis.fetch = async () => response(null, 401);
  let view;
  await act(async () => {
    view = TestRenderer.create(React.createElement(LoginPage));
    await tick();
  });
  assert.match(text(view), /密码已修改，请重新登录/);
  assert.match(text(view), /登录后回到 \/teacher-knowledge/);
  await act(async () => view.unmount());
});

test('密码错误与服务不可用分开提示', async () => {
  installWindow();
  let status = 401;
  globalThis.fetch = async (path) => (path === '/api/v1/accounts/me' ? response(null, 401) : response(null, status));
  let view;
  await act(async () => {
    view = TestRenderer.create(React.createElement(LoginPage));
    await tick();
  });
  await act(async () => {
    input(view.root, '账号').props.onChange({ target: { value: 'demo01' } });
    input(view.root, '密码').props.onChange({ target: { value: 'wrong-password' } });
  });
  await act(async () => {
    submit(view.root).props.onSubmit(event);
    await tick();
  });
  assert.match(text(view), /账号或密码不正确/);
  status = 503;
  await act(async () => {
    submit(view.root).props.onSubmit(event);
    await tick();
  });
  assert.match(text(view), /登录服务暂不可用/);
  assert.doesNotMatch(text(view), /账号或密码不正确/);
  await act(async () => view.unmount());
});

test('注册只发注册请求，不顺手登录', async () => {
  installWindow();
  const calls = [];
  globalThis.fetch = async (path, options = {}) => {
    calls.push({ path, method: options.method ?? 'GET' });
    if (path === '/api/v1/accounts/me') return response(null, 401);
    if (path === '/api/v1/accounts' && options.method === 'POST') return response({ message: '如果账号名可用，注册已完成' });
    throw new Error('unexpected ' + path);
  };
  let view;
  await act(async () => {
    view = TestRenderer.create(React.createElement(LoginPage));
    await tick();
  });
  await act(async () => {
    button(view.root, '去注册').props.onClick();
  });
  await act(async () => {
    input(view.root, '账号').props.onChange({ target: { value: 'student-new' } });
    input(view.root, '密码').props.onChange({ target: { value: 'student-password-123' } });
  });
  await act(async () => {
    submit(view.root).props.onSubmit(event);
    await tick();
  });
  assert.deepEqual(calls.filter((c) => c.method === 'POST').map((c) => c.path), ['/api/v1/accounts']);
  assert.match(text(view), /注册请求已提交/);
  assert.deepEqual(landing, []);
  await act(async () => view.unmount());
});
