import {test} from 'node:test';
import assert from 'node:assert/strict';
import React,{act} from 'react';
import TestRenderer from 'react-test-renderer';
import {TeacherAudit} from '../src/TeacherAudit.mjs';

globalThis.IS_REACT_ACT_ENVIRONMENT=true;
const response=(data,status=200)=>({status,ok:status>=200&&status<300,json:async()=>({data})});
const tick=()=>new Promise(resolve=>setTimeout(resolve,0));

const teacherMe=async path=>{
 if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
 if(path==='/api/v1/accounts/me')return response({username:'teacher',role:'teacher'});
 return null;
};

test('teacher sees audit events with metadata only',async()=>{
 const requests=[];
 globalThis.fetch=async path=>{
  requests.push(path);
  const base=await teacherMe(path);
  if(base)return base;
  if(path.startsWith('/api/v1/teacher/audit-events'))return response({limit:100,events:[
   {id:'evt-1',request_id:'req-1',actor:'demo02',actor_role:'teacher',action:'get',target:'/api/v1/teacher/{id}',result:'success',status:200,skill:'',tokens:'',duration_ms:3,created_at:'2026-12-05T03:10:00Z'},
   {id:'evt-2',request_id:'req-2',actor:'demo01',actor_role:'student',action:'post',target:'/api/v1/teacher/volunteer-overview',result:'denied',status:403,duration_ms:1,created_at:'2026-12-05T03:09:00Z'},
  ]});
  throw new Error(`unexpected request: ${path}`);
 };
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(TeacherAudit));await tick()});
 const rendered=JSON.stringify(view.toJSON());
 assert.match(rendered,/审计记录/);
 assert.match(rendered,/demo02/);
 assert.match(rendered,/\/api\/v1\/teacher\/\{id\}/);
 assert.match(rendered,/被拒绝/);
 assert.match(rendered,/200/);
 assert.match(rendered,/3 ms/);
 assert.doesNotMatch(rendered,/password|session_token/);
 assert.ok(requests.some(path=>path.startsWith('/api/v1/teacher/audit-events?limit=100')));
 await act(async()=>view.unmount());
});

test('audit filters are sent as query parameters',async()=>{
 const requests=[];
 globalThis.fetch=async path=>{
  requests.push(path);
  const base=await teacherMe(path);
  if(base)return base;
  if(path.startsWith('/api/v1/teacher/audit-events'))return response({limit:100,events:[]});
  throw new Error(`unexpected request: ${path}`);
 };
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(TeacherAudit));await tick()});
 const inputs=view.root.findAllByType('input');
 await act(async()=>{inputs[0].props.onChange({target:{value:'demo01'}});await tick()});
 const select=view.root.findAllByType('select')[0];
 await act(async()=>{select.props.onChange({target:{value:'denied'}});await tick()});
 await act(async()=>{view.root.findAllByType('form')[0].props.onSubmit({preventDefault(){}});await tick()});
 const last=requests.filter(path=>path.startsWith('/api/v1/teacher/audit-events')).pop();
 assert.match(last,/actor=demo01/);
 assert.match(last,/result=denied/);
 assert.match(JSON.stringify(view.toJSON()),/当前筛选条件下没有审计记录/);
 await act(async()=>view.unmount());
});

test('student cannot read audit events',async()=>{
 globalThis.fetch=async path=>{
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({username:'demo01',role:'student'});
  return response(null,403);
 };
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(TeacherAudit));await tick()});
 assert.match(JSON.stringify(view.toJSON()),/当前账号无权查看审计记录/);
 await act(async()=>view.unmount());
});
