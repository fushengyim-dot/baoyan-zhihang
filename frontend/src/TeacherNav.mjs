import React from 'react';

const h=React.createElement;
// One entry per teacher section. Every item is its own page: no separator string,
// and no student-facing page is mixed into the teacher workspace.
const links=[['/teacher-dashboard','数据后台'],['/teacher-students','学生情况'],['/teacher-documents','资料管理'],['/teacher-audit','审计记录'],['/teacher-catalog','院校与导师资料'],['/teacher-assistant','助手配置']];

export function TeacherNav({active}){
 return h('nav',{className:'teacher-tabs','aria-label':'教师工作区导航'},...links.map(([href,label])=>h('a',{key:href,href,className:active===href?'active':undefined,'aria-current':active===href?'page':undefined},label)));
}
