import React,{useEffect,useState} from 'react';
import {goLogin,signOutAndLeave} from './auth.mjs';

const h=React.createElement;

// Signing out always leaves for the shared login page. Signing a teacher out and
// a student in on the same teacher page is exactly what used to leave the page
// sitting inside the teacher workspace with a student session behind it.
export function TeacherAccount({username,role}){
 const [busy,setBusy]=useState(false);
 async function signOut(){
  setBusy(true);
  await signOutAndLeave();
 }
 return h('p',{className:'teacher-account'},`当前账号：${username}${role?'（'+(role==='teacher'?'教师':'学生')+'）':''}`,' ',h('button',{type:'button',className:'text-button',disabled:busy,onClick:()=>void signOut()},busy?'正在退出…':'退出登录'));
}

// Pages no longer host a login form of their own: an anonymous visitor is sent
// to /login carrying the current page as the return address.
export function LoginRequired({note}){
 useEffect(()=>{goLogin()},[]);
 return h('section',{className:'teacher-login','aria-label':'需要登录'},
  h('h2',null,'正在前往登录…'),
  h('p',{className:'meta'},note||'登录后回到本页。'));
}

// Kept so existing callers keep working; it behaves the same as LoginRequired.
export function TeacherLogin({note}){
 return h(LoginRequired,{note});
}
