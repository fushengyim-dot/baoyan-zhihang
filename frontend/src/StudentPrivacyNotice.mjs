import React from 'react';

const h=React.createElement;

export function StudentPrivacyNotice(){
 return h('aside',{className:'student-privacy-note','aria-label':'资料查看说明'},
  h('p',null,'你提交的档案、定位结果和志愿方案可由授权教师查看。系统会记录保存档案、生成定位、保存志愿方案的时间和版本；登录学生完成直接检索时，也会记录检索时间和本页结果条数。操作记录不保存档案正文、检索词或筛选内容；删除账号时会一并删除这些记录。'));
}
