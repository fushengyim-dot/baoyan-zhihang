import {test,after,beforeEach} from 'node:test';
import assert from 'node:assert/strict';
import React,{act} from 'react';
import TestRenderer from 'react-test-renderer';
import {VolunteerSimulation} from '../src/VolunteerSimulation.mjs';

globalThis.IS_REACT_ACT_ENVIRONMENT=true;
const response=(data,status=200)=>({status,ok:status>=200&&status<300,json:async()=>({data})});
const tick=()=>new Promise(resolve=>setTimeout(resolve,0));
const button=(root,label)=>root.findAllByType('button').find(item=>item.children.includes(label));
const choiceForm=root=>root.findAllByType('form').find(form=>form.props.className==='choice-editor');
const formEvent={preventDefault(){}};
const fixture=()=>({schema_version:2,qualification:{eligible:true,confirmed:true},acknowledged:true,fee:{paid:true,amount:0},personal_info:{basic:{name:'演示学生',institution:'北京交通大学',major:'计算机'},photo:{},household:{province:'北京市'},study_work:{school:'北京交通大学'},enrollment:{student_id:'20260001',level:'本科',enrollment_year:2023},contact:{phone:'13800000000',email:'student@example.edu.cn'},military:{},other:{}},choices:[],interview_notices:[],admission_notices:[],messages:[],version:1});
const submittedChoice=()=>({id:'choice-new',province:'北京市',institution:'北京大学',level:'硕士',college:'计算机学院',program:'计算机技术',study_mode:'全日制',research_direction:'不区分研究方向',advisor:'不区分导师',status:'waiting_interview',submitted_at:'2026-12-05T10:00:00Z',unlock_at:'2026-12-07T10:00:00Z'});

beforeEach(()=>{
 globalThis.window={location:{search:'?step=choices',pathname:'/simulation',href:'http://localhost/simulation?step=choices'},history:{pushState(_a,_b,url){globalThis.window.location.search=url.includes('?')?url.slice(url.indexOf('?')):''}},addEventListener(){},removeEventListener(){}};
});

test('student can submit and read a private choice through the account API',async()=>{
 const calls=[];let saved=fixture();
 globalThis.fetch=async(path,options={})=>{
  calls.push({path,method:options.method,body:options.body,headers:options.headers});
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({id:'student-1',role:'student'});
  if(path==='/api/v1/student-volunteer-system/me'&&options.method==='GET')return response(saved);
  if(path==='/api/v1/student-volunteer-system/me'&&options.method==='POST'){
   const action=JSON.parse(options.body);assert.equal(action.action,'submit_choice');
   saved={...saved,choices:[submittedChoice()],version:2};return response(saved);
  }
  throw new Error(`unexpected request: ${path}`);
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(VolunteerSimulation));await tick()});
 assert.equal(view.root.findAllByType('a').filter(link=>['信息检索','背景定位','推免志愿模拟'].includes(link.children[0])).length,3);
 assert.match(JSON.stringify(view.toJSON()),/演练环境，不连接学信网/);
 await act(async()=>button(view.root,'填报 / 添加志愿').props.onClick(formEvent));
 await act(async()=>{choiceForm(view.root).props.onSubmit(formEvent);await tick()});
 assert.match(JSON.stringify(view.toJSON()),/志愿已提交，48 小时内不可修改/);
 assert.match(JSON.stringify(view.toJSON()),/北京大学/);
 const save=calls.find(call=>call.method==='POST');
 assert.ok(save.headers['Idempotency-Key']);
 assert.equal(JSON.parse(save.body).choice.institution,'北京大学');
 await act(async()=>view.unmount());
});

test('anonymous and teacher identities cannot edit a student plan',async()=>{
 globalThis.fetch=async path=>{
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({id:'teacher-1',role:'teacher'});
  throw new Error(`unexpected request: ${path}`);
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(VolunteerSimulation));await tick()});
 assert.match(JSON.stringify(view.toJSON()),/教师账号不能编辑学生志愿方案/);
 await act(async()=>view.unmount());
 globalThis.fetch=async path=>path==='/api/v1/account-auth-mode'?response({mode:'account'}):response(null,401);
 await act(async()=>{view=TestRenderer.create(React.createElement(VolunteerSimulation));await tick()});
 assert.match(JSON.stringify(view.toJSON()),/请先进入背景定位完成登录/);
 await act(async()=>view.unmount());
});

test('choice retry reuses its key for unchanged contents and rotates it after an edit',async()=>{
 const writes=[];let document=fixture(),dropFirstResponse=true;
 globalThis.fetch=async(path,options={})=>{
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({id:'student-1',role:'student'});
  if(path==='/api/v1/student-volunteer-system/me'&&options.method==='GET')return response(document);
  if(path==='/api/v1/student-volunteer-system/me'&&options.method==='POST'){
   writes.push({body:options.body,key:options.headers['Idempotency-Key']});
   document={...document,choices:[submittedChoice()],version:document.version+1};
   if(dropFirstResponse){dropFirstResponse=false;throw new Error('response lost after server commit');}
   return response(document);
  }
  throw new Error(`unexpected request: ${path}`);
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(VolunteerSimulation));await tick()});
 await act(async()=>button(view.root,'填报 / 添加志愿').props.onClick(formEvent));
 await act(async()=>{choiceForm(view.root).props.onSubmit(formEvent);await tick()});
 assert.equal(view.root.findAllByProps({role:'alert'}).length,1);
 await act(async()=>{choiceForm(view.root).props.onSubmit(formEvent);await tick()});
 assert.equal(writes[0].key,writes[1].key);
 assert.equal(writes[0].body,writes[1].body);
 await act(async()=>button(view.root,'填报 / 添加志愿').props.onClick(formEvent));
 await act(async()=>{
  const input=view.root.findAllByType('label').find(item=>item.children[0]==='研究方向').findByType('input');
  input.props.onChange({target:{value:'人工智能'}});
 });
 await act(async()=>{choiceForm(view.root).props.onSubmit(formEvent);await tick()});
 assert.notEqual(writes[1].key,writes[2].key);
 await act(async()=>view.unmount());
});

test('page clears old account data and ignores a delayed document after visibility revalidation',async()=>{
 const oldDocument=globalThis.document,oldWindow=globalThis.window;
 let visibilityHandler,resolveOldDocument,accountChecks=0;
 globalThis.document={visibilityState:'visible',addEventListener:(name,handler)=>{if(name==='visibilitychange')visibilityHandler=handler;},removeEventListener(){}};
 globalThis.window={addEventListener(){},removeEventListener(){}};
 globalThis.fetch=async(path,options={})=>{
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me'){accountChecks++;return response({id:accountChecks===1?'student-1':'teacher-1',role:accountChecks===1?'student':'teacher'});}
  if(path==='/api/v1/student-volunteer-system/me'&&options.method==='GET')return new Promise(resolve=>{resolveOldDocument=()=>resolve(response({...fixture(),choices:[{...submittedChoice(),institution:'旧账号大学',program:'旧专业'}]}));});
  throw new Error(`unexpected request: ${path}`);
 };
 let view;
 try{
  await act(async()=>{view=TestRenderer.create(React.createElement(VolunteerSimulation));await tick()});
  assert.match(JSON.stringify(view.toJSON()),/正在读取推免演练系统/);
  await act(async()=>{visibilityHandler();await tick()});
  assert.match(JSON.stringify(view.toJSON()),/教师账号不能编辑学生志愿方案/);
  resolveOldDocument();
  await act(async()=>{await tick()});
  assert.doesNotMatch(JSON.stringify(view.toJSON()),/旧账号大学|旧专业/);
 }finally{
  if(view)await act(async()=>view.unmount());
  if(oldDocument===undefined)delete globalThis.document;else globalThis.document=oldDocument;
  if(oldWindow===undefined)delete globalThis.window;else globalThis.window=oldWindow;
 }
});

after(()=>{delete globalThis.fetch;delete globalThis.window;delete globalThis.IS_REACT_ACT_ENVIRONMENT;});
