import React,{useEffect,useState} from 'react';
import {TeacherNav} from './TeacherNav.mjs';
import {LoginRequired} from './TeacherLogin.mjs';
import {goHome} from './auth.mjs';
import {scenarioTime} from './scenarioTime.mjs';

const h=React.createElement;

async function read(path){
 const response=await fetch(path,{credentials:'same-origin'});
 const body=await response.json();
 if(!response.ok){const error=new Error(body.message||'请求失败');error.status=response.status;throw error;}
 return body.data;
}

const results=[['','全部结果'],['success','成功'],['denied','被拒绝'],['rejected','参数被拒'],['failed','服务失败']];
const resultLabels={success:'成功',denied:'被拒绝',rejected:'参数被拒',failed:'服务失败'};

export function TeacherAudit(){
 const [actor,setActor]=useState('');
 const [result,setResult]=useState('');
 const [target,setTarget]=useState('');
 const [events,setEvents]=useState([]);
 const [state,setState]=useState('loading');
 const [reloadKey,setReloadKey]=useState(0);

 useEffect(()=>{
  let mounted=true;
  (async()=>{
   try{
    const mode=await read('/api/v1/account-auth-mode');
    if(mode.mode!=='account'&&mode.mode!=='synthetic')throw new Error('invalid authentication mode');
    let me;
    try{me=await read('/api/v1/accounts/me');}catch(err){if(mounted)setState(err.status===401?'login':'error');return;}
    if(me.role!=='teacher'){if(mounted)setState('login');goHome(me.role);return;}
    const query=new URLSearchParams({limit:'100'});
    if(actor.trim())query.set('actor',actor.trim());
    if(result)query.set('result',result);
    if(target.trim())query.set('target',target.trim());
    const payload=await read(`/api/v1/teacher/audit-events?${query.toString()}`);
    if(!mounted)return;
    setEvents(Array.isArray(payload?.events)?payload.events:[]);
    setState(payload?.events?.length?'ready':'empty');
   }catch(err){if(mounted)setState(err.status===403?'forbidden':'error');}
  })();
  return()=>{mounted=false;};
 },[reloadKey]);

 const submit=event=>{event.preventDefault();setState('loading');setReloadKey(value=>value+1);};

 const form=h('form',{className:'teacher-filter audit-filter',onSubmit:submit},
  h('label',null,'操作人账号',h('input',{type:'search',value:actor,maxLength:64,placeholder:'模糊匹配，留空为全部',onChange:event=>setActor(event.target.value)})),
  h('label',null,'结果',h('select',{value:result,onChange:event=>setResult(event.target.value)},...results.map(([value,label])=>h('option',{key:value,value},label)))),
  h('label',null,'对象（接口路径）',h('input',{type:'search',value:target,maxLength:120,placeholder:'例如 /api/v1/teacher',onChange:event=>setTarget(event.target.value)})),
  h('button',{type:'submit'},'查询'));

 const table=events.length?h('div',{className:'table-scroll'},h('table',{className:'teacher-table audit-table'},
  h('thead',null,h('tr',null,...['时间','操作人','角色','动作','对象','结果','状态码','用时'].map(label=>h('th',{key:label},label)))),
  h('tbody',null,...events.map(event=>h('tr',{key:event.id},
   h('td',null,scenarioTime(event.created_at)),
   h('td',null,event.actor||'anonymous'),
   h('td',null,event.actor_role||'未记录'),
   h('td',null,String(event.action||'').toUpperCase()),
   h('td',null,event.target||'—'),
   h('td',null,h('span',{className:`stage-pill audit-${event.result}`},resultLabels[event.result]||event.result)),
   h('td',null,String(event.status)),
   h('td',null,`${event.duration_ms} ms`))))))
  :null;

 return h('main',{className:'portal teacher-dashboard'},
  h('header',{className:'portal-header'},
   h('div',null,h('p',{className:'portal-kicker'},'教师工作区'),h('h1',null,'审计记录'),h('p',null,'按操作人、结果与接口路径查询接口访问留痕。只记录元数据，不保存请求正文、密码或会话令牌。')),
   h(TeacherNav,{active:'/teacher-audit'})),
  form,
  h('p',{className:'meta'},'最多显示最近 100 条；时间按演练情境时间显示。审计写入失败只记服务日志，不影响业务响应。'),
  state==='loading'&&h('p',{role:'status'},'正在读取审计记录…'),
  state==='login'&&h(LoginRequired,{note:'审计记录仅对教师账号开放。'}),
  state==='forbidden'&&h('p',{role:'alert'},'当前账号无权查看审计记录。'),
  state==='error'&&h('p',{role:'alert'},'审计记录读取失败，请稍后重试。'),
  state==='empty'&&h('p',null,'当前筛选条件下没有审计记录。'),
  table,
  h('p',{className:'data-note'},'审计对象已把账号、学生等标识段替换为 {id}，便于聚合统计且不泄露个人标识。'));
}
