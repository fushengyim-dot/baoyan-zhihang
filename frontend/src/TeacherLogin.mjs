import React,{useState} from 'react';
import {DemoAccountHints} from './DemoAccountHints.mjs';

const h=React.createElement;

// TeacherLogin keeps teacher authentication inside the teacher workspace so a teacher
// never has to leave for a student-facing page just to sign in.
// TeacherAccount shows the signed-in identity and lets the user switch accounts
// without leaving the teacher workspace.
export function TeacherAccount({username,role,onSignedOut}){
 const [busy,setBusy]=useState(false);
 async function signOut(){
  setBusy(true);
  try{
   await fetch('/api/v1/sessions/current',{method:'DELETE',credentials:'same-origin'});
   onSignedOut?.();
  }catch{/* the caller re-reads the session after signing out */}
  finally{setBusy(false);}
 }
 return h('p',{className:'teacher-account'},`当前账号：${username}${role?'（'+(role==='teacher'?'教师':'学生')+'）':''}`,' ',h('button',{type:'button',className:'text-button',disabled:busy,onClick:()=>void signOut()},busy?'正在退出…':'退出登录'));
}

export function TeacherLogin({onSuccess,note}){
 const [username,setUsername]=useState(''),[password,setPassword]=useState('');
 const [busy,setBusy]=useState(false),[error,setError]=useState('');
 async function submit(event){
  event.preventDefault();
  if(busy)return;
  setBusy(true);setError('');
  try{
   const response=await fetch('/api/v1/sessions',{method:'POST',credentials:'same-origin',headers:{'Content-Type':'application/json'},body:JSON.stringify({username:username.trim(),password})});
   if(response.ok){setPassword('');onSuccess?.();return;}
   setError(response.status===401?'账号或密码不正确。':response.status===400?'请填写账号与密码。':'登录服务暂不可用，请稍后重试。');
  }catch{setError('网络异常，请稍后重试。');}
  finally{setBusy(false);}
 }
 return h('section',{className:'teacher-login','aria-label':'教师登录'},
  h('h2',null,'教师登录'),
  h('p',{className:'meta'},note||'教师工作区需要教师账号；登录后本页内容自动刷新。'),
  h(DemoAccountHints,null),
  h('form',{onSubmit:e=>void submit(e)},
   h('label',null,'账号',h('input',{required:true,autoComplete:'username',maxLength:120,value:username,disabled:busy,onChange:e=>setUsername(e.target.value)})),
   h('label',null,'密码',h('input',{required:true,type:'password',autoComplete:'current-password',maxLength:200,value:password,disabled:busy,onChange:e=>setPassword(e.target.value)})),
   h('button',{type:'submit',disabled:busy},busy?'正在登录…':'登录')),
  error&&h('p',{role:'alert'},error));
}
