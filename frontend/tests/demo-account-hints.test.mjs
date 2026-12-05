import { test } from 'node:test';
import assert from 'node:assert/strict';
import React, { act } from 'react';
import TestRenderer from 'react-test-renderer';
import { DemoAccountHints } from '../src/DemoAccountHints.mjs';

globalThis.IS_REACT_ACT_ENVIRONMENT = true;
const text = (root) => JSON.stringify(root.toJSON());

test('没有注入演示账号时不渲染任何提示', async () => {
  let view;
  await act(async () => { view = TestRenderer.create(React.createElement(DemoAccountHints)); });
  assert.equal(view.toJSON(), null);
});

test('注入后按角色列出账号与口令，并标明仅用于课程演示', async () => {
  let view;
  await act(async () => {
    view = TestRenderer.create(React.createElement(DemoAccountHints, {
      accounts: [
        { role: 'student', username: 's-demo', password: 's-pass' },
        { role: 'teacher', username: 't-demo', password: 't-pass' },
      ],
    }));
  });
  const rendered = text(view);
  assert.match(rendered, /仅用于课程演示/);
  assert.match(rendered, /学生：s-demo \/ s-pass/);
  assert.match(rendered, /教师：t-demo \/ t-pass/);
  assert.match(rendered, /合成演示账号/);
});
