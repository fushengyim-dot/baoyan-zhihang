import {test,after} from 'node:test';
import assert from 'node:assert/strict';
import React,{act} from 'react';
import TestRenderer from 'react-test-renderer';
import {TeacherDocuments} from '../src/TeacherDocuments.mjs';
globalThis.IS_REACT_ACT_ENVIRONMENT=true;
const response=(data,status=200)=>({status,ok:status>=200&&status<300,json:async()=>({data})});
const tick=()=>new Promise(r=>setTimeout(r,0));
const input=(root,label)=>root.findAllByType('label').find(x=>x.children[0]===label).findByType('input');
const button=(root,label)=>root.findAllByType('button').find(x=>x.children.includes(label));
const form=(root,label)=>root.findAllByType('form').find(x=>x.findAllByType('button').some(b=>b.children.includes(label)));
const event={preventDefault(){}};
test('document page distinguishes anonymous, student and authentication failure',async()=>{
 for(const [data,status,expected] of [[null,401,'请先登录'],[{username:'student',role:'student'},200,'上传和审核仅限教师'],[null,503,'重新检查登录']]){globalThis.fetch=async()=>response(data,status);let view;await act(async()=>{view=TestRenderer.create(React.createElement(TeacherDocuments));await tick()});assert.match(JSON.stringify(view.toJSON()),new RegExp(expected));assert.equal(view.root.findAllByProps({type:'file'}).length,0);await act(async()=>view.unmount())}
});
test('upload retry preserves key; unsaved corrections disable publication; expiry clears private text',async()=>{
 const keys=[];let attempt=0,expired=false;
 let review={id:'document-id',text:'private synthetic text',institution:'',official_url:'',version:0,status:'pending'};
 globalThis.fetch=async(path,opts)=>{
  if(path==='/api/v1/accounts/me')return response({username:'teacher',role:'teacher'});
  if(path==='/api/v1/teacher-information/extraction-tasks'){keys.push(opts.headers['Idempotency-Key']);return ++attempt===1?response(null,503):response({id:'00000000-0000-4000-8000-000000000001',status:'succeeded',attempts:1,document_id:'00000000-0000-4000-8000-000000000001'},202)}
  if(path.endsWith('/review')&&opts.method==='GET')return response(review);
  if(path.endsWith('/review')&&opts.method==='PUT'){if(expired)return response(null,401);review={...review,...JSON.parse(opts.body),version:1,status:'reviewed'};return response(review)}
  throw new Error('unexpected request');
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(TeacherDocuments));await tick()});
 await act(async()=>{input(view.root,'资料标题').props.onChange({target:{value:'Synthetic'}});input(view.root,'原始文件').props.onChange({target:{files:[new File(['synthetic'],'notice.docx')]}})});
 await act(async()=>{form(view.root,'提交提取任务').props.onSubmit(event);await tick()});assert.match(JSON.stringify(view.toJSON()),/可以重试/);
 await act(async()=>{form(view.root,'提交提取任务').props.onSubmit(event);await tick()});assert.equal(keys.length,2);assert.equal(keys[0],keys[1]);assert.equal(button(view.root,'发布').props.disabled,true);
 await act(async()=>{input(view.root,'来源院校或机构').props.onChange({target:{value:'Synthetic University'}});input(view.root,'官方来源地址（https）').props.onChange({target:{value:'https://example.invalid'}})});
 await act(async()=>{form(view.root,'保存审核').props.onSubmit(event);await tick()});assert.equal(button(view.root,'发布').props.disabled,false);
 await act(async()=>view.root.findByType('textarea').props.onChange({target:{value:'edited private text'}}));assert.equal(button(view.root,'发布').props.disabled,true);assert.equal(button(view.root,'查询 / 继续查询').props.disabled,true);assert.equal(button(view.root,'读取提取结果').props.disabled,true);
 expired=true;await act(async()=>{form(view.root,'保存审核').props.onSubmit(event);await tick()});assert.doesNotMatch(JSON.stringify(view.toJSON()),/edited private text/);assert.match(JSON.stringify(view.toJSON()),/请先登录/);await act(async()=>view.unmount());
});
after(()=>{delete globalThis.fetch});

test('terminal failure resubmits with a new key; double click creates only one request',async()=>{
 const id='00000000-0000-4000-8000-000000000001',keys=[];let release;
 globalThis.fetch=async(path,options)=>{if(path==='/api/v1/accounts/me')return response({username:'teacher',role:'teacher'});if(path.endsWith('/extraction-tasks')){keys.push(options.headers['Idempotency-Key']);if(keys.length===1)return new Promise(r=>release=()=>r(response({id,status:'failed',attempts:5,failure_code:'attempts_exhausted'},202)));return response({id,status:'failed',attempts:1,failure_code:'extraction_failed'},202)}throw new Error('unexpected');};
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(TeacherDocuments));await tick()});
 await act(async()=>{input(view.root,'资料标题').props.onChange({target:{value:'Synthetic'}});input(view.root,'原始文件').props.onChange({target:{files:[new File(['synthetic'],'test.docx')]}})});
 await act(async()=>{const submit=form(view.root,'提交提取任务').props.onSubmit;submit(event);submit(event);await tick()});assert.equal(keys.length,1);
 await act(async()=>{release();await tick()});assert.match(JSON.stringify(view.toJSON()),/提取失败/);assert.equal(button(view.root,'提交提取任务').props.disabled,true);
 await act(async()=>{button(view.root,'重新提交提取').props.onClick(event);await tick()});assert.equal(keys.length,2);assert.notEqual(keys[0],keys[1]);await act(async()=>view.unmount());
});

test('document page clears review text and ignores a delayed prior-teacher response after visibility revalidation',async()=>{
 const oldDocument=globalThis.document,oldWindow=globalThis.window;
 let visibilityHandler,resolveReview,accountChecks=0;
 globalThis.document={visibilityState:'visible',addEventListener:(name,handler)=>{if(name==='visibilitychange')visibilityHandler=handler;},removeEventListener:()=>{}};
 globalThis.window={addEventListener:()=>{},removeEventListener:()=>{}};
 globalThis.fetch=async(path,options={})=>{
  if(path==='/api/v1/accounts/me'){accountChecks++;return response({username:accountChecks===1?'teacher':'student',role:accountChecks===1?'teacher':'student'});}
  if(path==='/api/v1/teacher-information/documents/document-1/review')return new Promise(resolve=>{resolveReview=()=>resolve(response({id:'document-1',text:'旧教师私密审核文本',institution:'合成学校',official_url:'https://example.invalid',version:1,status:'reviewed'}));});
  if(path.startsWith('/api/v1/published-documents?'))return response([]);
  throw new Error(`unexpected request: ${path} ${options.method||'GET'}`);
 };
 let view;
 try{
  await act(async()=>{view=TestRenderer.create(React.createElement(TeacherDocuments));await tick()});
  await act(async()=>{input(view.root,'资料编号').props.onChange({target:{value:'document-1'}});form(view.root,'读取 / 重试').props.onSubmit(event);await tick()});
  await act(async()=>{visibilityHandler();await tick()});
  assert.match(JSON.stringify(view.toJSON()),/上传和审核仅限教师/);
  resolveReview();
  await act(async()=>{await tick()});
  assert.doesNotMatch(JSON.stringify(view.toJSON()),/旧教师私密审核文本|合成学校/);
 }finally{
  if(view)await act(async()=>view.unmount());
  if(oldDocument===undefined)delete globalThis.document;else globalThis.document=oldDocument;
  if(oldWindow===undefined)delete globalThis.window;else globalThis.window=oldWindow;
 }
});
