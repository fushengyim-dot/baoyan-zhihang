import {test} from 'node:test';
import assert from 'node:assert/strict';
import React from 'react';
import {renderToStaticMarkup} from 'react-dom/server';
import {StudentNav} from '../src/StudentNav.mjs';

// A 批任务 2.4：学生导航角色边界。
// 判据：学生端只出现“信息检索 / 背景定位 / 推免志愿模拟”三个入口。
test('学生导航只保留三个学生入口，不含教师工具', () => {
  const html = renderToStaticMarkup(React.createElement(StudentNav, {active: 'information'}));
  assert.ok(html.includes('信息检索'), '学生导航应包含信息检索');
  assert.ok(html.includes('背景定位'), '学生导航应包含背景定位');
  assert.ok(html.includes('推免志愿模拟'), '学生导航应包含推免志愿模拟');
  assert.ok(!html.includes('资料检索'), '学生导航不得包含资料检索');
  assert.ok(!html.includes('解题助手'), '学生导航不得包含解题助手');
  assert.ok(!html.includes('/knowledge'), '学生导航不得链接 /knowledge');
  assert.ok(!html.includes('/chat'), '学生导航不得链接 /chat');
  assert.equal((html.match(/<a /g) || []).length, 3, `学生导航应只有 3 个链接，实际 ${(html.match(/<a /g) || []).length} 个`);
});
