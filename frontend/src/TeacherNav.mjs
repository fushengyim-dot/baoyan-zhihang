import React from 'react';

const h=React.createElement;
const links=[['/teacher-dashboard','数据后台'],['/teacher-students','学生情况'],['/teacher-documents','资料管理'],['/teacher-audit','审计记录'],['/teacher-catalog','院校与导师资料'],['/teacher-assistant','助手配置']];

export function TeacherNav({active}){
 return h('nav',{className:'utility-nav','aria-label':'教师工作区导航'},...links.map(([href,label],index)=>h(React.Fragment,{key:href},index>0&&h('span',{'aria-hidden':'true'},' · '),h('a',{href,'aria-current':active===href?'page':undefined,className:active===href?'current':''},label))));
}
