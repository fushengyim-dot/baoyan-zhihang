import {test,after} from 'node:test';
import assert from 'node:assert/strict';
import React,{act} from 'react';
import TestRenderer from 'react-test-renderer';
import {VolunteerSimulation} from '../src/VolunteerSimulation.mjs';

globalThis.IS_REACT_ACT_ENVIRONMENT=true;
const response=(data,status=200)=>({status,ok:status>=200&&status<300,json:async()=>({data})});
const tick=()=>new Promise(resolve=>setTimeout(resolve,0));
const input=(root,label)=>root.findAllByType('label').find(item=>item.children[0]===label).findByType('input');
const button=(root,label)=>root.findAllByType('button').find(item=>item.children.includes(label));
const submit=(root,label)=>root.findAllByType('form').find(form=>form.findAllByType('button').some(item=>item.children.includes(label)));
const formEvent={preventDefault(){}};

test('student can add, save, and read a private ordered plan through the account API',async()=>{
 const calls=[];let saved=null;
 globalThis.fetch=async(path,options={})=>{
  calls.push({path,method:options.method,body:options.body,headers:options.headers});
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({id:'student-1',role:'student'});
  if(path==='/api/v1/student-volunteer-plans/me'&&options.method==='GET')return saved?response(saved):response(null,404);
  if(path==='/api/v1/student-volunteer-plans/me'&&options.method==='PUT'){
   saved=JSON.parse(options.body);return response({id:'plan-1',version:1});
  }
  throw new Error(`unexpected request: ${path}`);
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(VolunteerSimulation));await tick()});
 assert.equal(view.root.findAllByType('a').filter(link=>['信息检索','背景定位','推免志愿模拟'].includes(link.children[0])).length,3);
 assert.match(JSON.stringify(view.toJSON()),/仅代表大体区间，具体去向还需考量个人能力等其他因素，仅作参考/);
 assert.doesNotMatch(JSON.stringify(view.toJSON()),/内部数据导入|外部来源核验|估算规则校准/);
 await act(async()=>{
  input(view.root,'院校').props.onChange({target:{value:'东南大学'}});
  input(view.root,'学院（可选）').props.onChange({target:{value:'计算机学院'}});
  input(view.root,'专业 / 项目').props.onChange({target:{value:'计算机科学与技术'}});
 });
 await act(async()=>{submit(view.root,'加入志愿').props.onSubmit(formEvent);});
 assert.match(JSON.stringify(view.toJSON()),/东南大学/);
 await act(async()=>{button(view.root,'保存方案').props.onClick(formEvent);await tick()});
 assert.match(JSON.stringify(view.toJSON()),/方案已保存/);
 const save=calls.find(call=>call.method==='PUT');
 assert.ok(save.headers['Idempotency-Key']);
 assert.deepEqual(JSON.parse(save.body).choices,[{institution:'东南大学',college:'计算机学院',program:'计算机科学与技术'}]);
 await act(async()=>view.unmount());
});

test('anonymous and teacher identities cannot edit a student plan',async()=>{
 globalThis.fetch=async(path)=>{
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({id:'teacher-1',role:'teacher'});
  throw new Error(`unexpected request: ${path}`);
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(VolunteerSimulation));await tick()});
 assert.match(JSON.stringify(view.toJSON()),/教师账号不能编辑学生志愿方案/);
 await act(async()=>view.unmount());
 globalThis.fetch=async(path)=>path==='/api/v1/account-auth-mode'?response({mode:'account'}):response(null,401);
 await act(async()=>{view=TestRenderer.create(React.createElement(VolunteerSimulation));await tick()});
 assert.match(JSON.stringify(view.toJSON()),/请先进入背景定位完成登录/);
 await act(async()=>view.unmount());
});

test('plan save retry reuses its key for unchanged contents and rotates it after an edit',async()=>{
 const writes=[],committed=new Map();let version=0,dropFirstResponse=true;
 globalThis.fetch=async(path,options={})=>{
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({id:'student-1',role:'student'});
  if(path==='/api/v1/student-volunteer-plans/me'&&options.method==='GET')return response(null,404);
  if(path==='/api/v1/student-volunteer-plans/me'&&options.method==='PUT'){
   writes.push({body:options.body,key:options.headers['Idempotency-Key']});
   let result=committed.get(options.headers['Idempotency-Key']);
   if(!result){result={id:'plan-1',version:++version};committed.set(options.headers['Idempotency-Key'],result);}
   if(dropFirstResponse){dropFirstResponse=false;throw new Error('response lost after server commit');}
   return response(result);
  }
  throw new Error(`unexpected request: ${path}`);
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(VolunteerSimulation));await tick()});
 await act(async()=>{
  input(view.root,'院校').props.onChange({target:{value:'东南大学'}});
  input(view.root,'专业 / 项目').props.onChange({target:{value:'计算机科学与技术'}});
 });
 await act(async()=>submit(view.root,'加入志愿').props.onSubmit(formEvent));
 await act(async()=>{button(view.root,'保存方案').props.onClick(formEvent);await tick()});
 assert.match(JSON.stringify(view.toJSON()),/保存失败/);
 await act(async()=>{button(view.root,'保存方案').props.onClick(formEvent);await tick()});
 assert.equal(writes[0].key,writes[1].key);
 assert.equal(writes[0].body,writes[1].body);
 await act(async()=>input(view.root,'方案名称').props.onChange({target:{value:'更新后的志愿方案'}}));
 await act(async()=>{button(view.root,'保存方案').props.onClick(formEvent);await tick()});
 assert.notEqual(writes[1].key,writes[2].key);
 await act(async()=>view.unmount());
});

test('plan page clears old account data and ignores a delayed plan after visibility revalidation',async()=>{
 const oldDocument=globalThis.document,oldWindow=globalThis.window;
 let visibilityHandler,resolveOldPlan,accountChecks=0;
 globalThis.document={visibilityState:'visible',addEventListener:(name,handler)=>{if(name==='visibilitychange')visibilityHandler=handler;},removeEventListener:()=>{}};
 globalThis.window={addEventListener:()=>{},removeEventListener:()=>{}};
 globalThis.fetch=async(path,options={})=>{
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me'){accountChecks++;return response({id:accountChecks===1?'student-1':'teacher-1',role:accountChecks===1?'student':'teacher'});}
  if(path==='/api/v1/student-volunteer-plans/me'&&options.method==='GET')return new Promise(resolve=>{resolveOldPlan=()=>resolve(response({title:'旧账号志愿方案',choices:[{institution:'旧账号大学',program:'旧专业'}]}));});
  throw new Error(`unexpected request: ${path}`);
 };
 let view;
 try{
  await act(async()=>{view=TestRenderer.create(React.createElement(VolunteerSimulation));await tick()});
  assert.match(JSON.stringify(view.toJSON()),/正在读取你的志愿方案/);
  await act(async()=>{visibilityHandler();await tick()});
  assert.match(JSON.stringify(view.toJSON()),/教师账号不能编辑学生志愿方案/);
  resolveOldPlan();
  await act(async()=>{await tick()});
  assert.doesNotMatch(JSON.stringify(view.toJSON()),/旧账号志愿方案|旧账号大学/);
 }finally{
  if(view)await act(async()=>view.unmount());
  if(oldDocument===undefined)delete globalThis.document;else globalThis.document=oldDocument;
  if(oldWindow===undefined)delete globalThis.window;else globalThis.window=oldWindow;
 }
});

after(()=>{delete globalThis.fetch;delete globalThis.IS_REACT_ACT_ENVIRONMENT;});
