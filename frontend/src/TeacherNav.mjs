import React from 'react';

const h = React.createElement;
// One entry per teacher section. Every item is its own page: no separator string,
// and no student-facing page is mixed into the teacher workspace.
// 第三项是导航下方那句“这页能干什么”，改写时保持一句话、说清输入与产出。
const links = [
  ['/teacher-dashboard', '数据后台', '看学生进度、演练状态和名额占用，一眼判断谁卡住了。'],
  ['/teacher-students', '学生情况', '按账号或院校查单个学生的档案、志愿与待确认通知。'],
  ['/teacher-documents', '资料入库', '上传原始文件（含 Excel），提取文字、人工核对后入库；发布后 AI 对话能引用，学生能在“可追溯资料检索”里查到标题与片段，但看不到原始文件与来源链接。'],
  ['/teacher-knowledge', '知识库', '查已提交的资料进了库没有、切了多少块，按关键词看库里有什么。'],
  ['/teacher-chat', 'AI 对话', '就你发布的资料提问，回答带引用；技能挂的工具会显示调用结果。'],
  ['/teacher-audit', '审计记录', '查谁在什么时候做了什么：登录、检索、对话、审核、发布。'],
  ['/teacher-catalog', '院校目录', '维护院校、项目、导师条目和官方来源链接；发布后学生端“信息检索”的院校目录里可见，不进知识库、不参与 AI 检索。'],
  ['/teacher-assistant', '助手配置', '改助手的提示词、技能和工具挂载；改完对下一轮对话生效。'],
];

export function TeacherNav({ active }) {
  const current = links.find(([href]) => href === active);
  return h(React.Fragment, null,
    h('nav', { className: 'teacher-tabs', 'aria-label': '教师工作区导航' },
      ...links.map(([href, label, hint]) => h('a', {
        key: href, href, title: hint,
        className: active === href ? 'active' : undefined,
        'aria-current': active === href ? 'page' : undefined,
      }, label))),
    current ? h('p', { className: 'teacher-nav-hint' }, current[2]) : null);
}
