import React from 'react';

const h=React.createElement;
const areas=[
 ['information','/information','信息检索'],
 ['positioning','/positioning','背景定位'],
 ['simulation','/simulation','推免志愿模拟'],
 ['knowledge','/knowledge','资料检索'],
 ['chat','/chat','解题助手'],
];

export function StudentNav({active}){
 return h('nav',{className:'portal-nav','aria-label':'学生主栏目'},...areas.map(([id,href,label])=>
  h('a',{key:id,href,className:active===id?'active':undefined,'aria-current':active===id?'page':undefined},label)));
}
