import React from 'react';

const h=React.createElement;

export function DemoAccountHints(){
 return h('aside',{className:'demo-account-hints','aria-label':'本地演示账号'},
  h('strong',null,'演示账号（仅用于本地课程演示）'),
  h('p',null,'学生：demo01 / Demo123456789012'),
  h('p',null,'教师：demo02 / Teacher123456789012'),
  h('small',null,'请勿使用真实账号或真实密码；教师入口用于展示资料、学生情况与助手配置。'));
}
