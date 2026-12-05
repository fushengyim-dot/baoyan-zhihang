import {test,after} from 'node:test';
import assert from 'node:assert/strict';
import React,{act} from 'react';
import TestRenderer from 'react-test-renderer';
import {TeacherDocuments} from '../src/TeacherDocuments.mjs';
globalThis.IS_REACT_ACT_ENVIRONMENT=true;
const response=(data,status=200)=>({status,ok:status>=200&&status<300,json:async()=>({data})});
const tick=()=>new Promise(r=>setTimeout(r,0));
const input=(root,label)=>root.findAllByType('label').find(x=>x.children[0]===label).findByType('input');
const textarea=(root)=>root.findByType('textarea');
const button=(root,label)=>root.findAllByType('button').find(x=>x.children.includes(label));
const formWith=(root,label)=>root.findAllByType('form').find(x=>x.findAllByType('button').some(b=>b.children.includes(label)));
const event={preventDefault(){}};
const pick=(root,name)=>input(root,'原始文件').props.onChange({target:{files:[new File(['synthetic body'],name)]}});

test('document page distinguishes anonymous, student and dependency failure',async()=>{
 const cases=[[null,401,'正在前往登录'],[{username:'student',role:'student'},200,'正在前往登录'],[null,503,'服务暂不可用']];
 for(const [data,status,expected] of cases){
  globalThis.fetch=async()=>response(data,status);
  let view;await act(async()=>{view=TestRenderer.create(React.createElement(TeacherDocuments));await tick()});
  const tree=JSON.stringify(view.toJSON());
  assert.match(tree,new RegExp(expected));
  assert.equal(view.root.findAllByProps({type:'file'}).length,0);
  if(status===503)assert.ok(button(view.root,'重新检查登录'));
  await act(async()=>view.unmount());
 }
});

test('upload extracts text, editing marks dirty, saving with expected_version enables publish',async()=>{
 const calls=[];let review={id:'doc-1',text:'提取出的正文',institution:'',official_url:'',version:0,status:'pending'};
 globalThis.fetch=async(path,options={})=>{
  calls.push({path,method:options.method??'GET',body:options.body,headers:options.headers??{}});
  if(path==='/api/v1/accounts/me')return response({username:'teacher',role:'teacher'});
  if(path==='/api/v1/teacher-information/documents'&&options.method==='POST')return response({id:'doc-1',review_status:'pending'},201);
  if(path.endsWith('/doc-1/review')&&options.method==='GET')return response(review);
  if(path.endsWith('/doc-1/review')&&options.method==='PUT'){const body=JSON.parse(options.body);review={...review,institution:body.institution,official_url:body.official_url,text:body.text,version:1,status:'reviewed'};return response(review)}
  if(path.endsWith('/doc-1/publish')){review={...review,version:2,status:'published'};return response(review)}
  throw new Error('unexpected '+path);
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(TeacherDocuments));await tick()});
 await act(async()=>{input(view.root,'资料标题').props.onChange({target:{value:'合成资料'}});pick(view.root,'notice.docx')});
 await act(async()=>{formWith(view.root,'上传并提取文字').props.onSubmit(event);await tick()});
 const upload=calls.find(c=>c.method==='POST'&&c.path==='/api/v1/teacher-information/documents');
 assert.ok(upload.body instanceof FormData);
 assert.match(String(upload.headers['Idempotency-Key']),/\S+/);
 assert.match(JSON.stringify(view.toJSON()),/核对提取内容/);
 assert.equal(textarea(view.root).props.value,'提取出的正文');

 await act(async()=>textarea(view.root).props.onChange({target:{value:'编辑后的正文'}}));
 assert.match(JSON.stringify(view.toJSON()),/有未保存的修改/);
 assert.equal(button(view.root,'发布').props.disabled,true);

 await act(async()=>{input(view.root,'来源院校或机构').props.onChange({target:{value:'合成大学'}})});
 await act(async()=>{input(view.root,'官方来源地址（https）').props.onChange({target:{value:'https://example.invalid'}})});
 await act(async()=>{formWith(view.root,'保存审核').props.onSubmit(event);await tick()});
 const put=calls.find(c=>c.method==='PUT');
 assert.equal(JSON.parse(put.body).expected_version,0);
 assert.equal(button(view.root,'发布').props.disabled,false);

 await act(async()=>{button(view.root,'发布').props.onClick(event);await tick()});
 assert.match(JSON.stringify(view.toJSON()),/资料已发布/);
 await act(async()=>view.unmount());
});

test('retry keeps the upload key, changing the file rotates it, double submit sends once',async()=>{
 const keys=[];let pending=false,releaseUpload=null,fail=true;
 globalThis.fetch=async(path,options={})=>{
  if(path==='/api/v1/accounts/me')return response({username:'teacher',role:'teacher'});
  if(path==='/api/v1/teacher-information/documents'){
   keys.push(options.headers['Idempotency-Key']);
   if(fail)return response(null,503);
   if(pending)return new Promise(r=>{releaseUpload=()=>r(response({id:'doc-2',review_status:'pending'},201))});
   return response({id:'doc-2',review_status:'pending'},201);
  }
  if(path.endsWith('/review'))return response({id:'doc-2',text:'正文',institution:'',official_url:'',version:0,status:'pending'});
  throw new Error('unexpected '+path);
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(TeacherDocuments));await tick()});
 await act(async()=>{input(view.root,'资料标题').props.onChange({target:{value:'合成资料'}});pick(view.root,'a.md')});
 await act(async()=>{formWith(view.root,'上传并提取文字').props.onSubmit(event);await tick()});
 assert.match(JSON.stringify(view.toJSON()),/服务暂不可用/);
 await act(async()=>{formWith(view.root,'上传并提取文字').props.onSubmit(event);await tick()});
 assert.equal(keys.length,2);
 assert.equal(keys[0],keys[1]);

 fail=false;pending=true;
 await act(async()=>{const submit=formWith(view.root,'上传并提取文字').props.onSubmit;submit(event);submit(event);await tick()});
 assert.equal(keys.length,3);
 await act(async()=>{releaseUpload();await tick()});
 assert.match(JSON.stringify(view.toJSON()),/核对提取内容/);

 await act(async()=>{pick(view.root,'b.md')});
 await act(async()=>{formWith(view.root,'上传并提取文字').props.onSubmit(event);await tick()});
 assert.equal(keys.length,4);
 assert.notEqual(keys[3],keys[2]);
 await act(async()=>view.unmount());
});

test('visibility revalidation drops review text and ignores a delayed prior-teacher response',async()=>{
 const oldDocument=globalThis.document,oldWindow=globalThis.window;
 let visibilityHandler,resolveReview,accountChecks=0;
 globalThis.document={visibilityState:'visible',addEventListener:(name,handler)=>{if(name==='visibilitychange')visibilityHandler=handler;},removeEventListener:()=>{}};
 globalThis.window={addEventListener:()=>{},removeEventListener:()=>{}};
 globalThis.fetch=async(path)=>{
  if(path==='/api/v1/accounts/me'){accountChecks++;return response({username:accountChecks===1?'teacher':'student',role:accountChecks===1?'teacher':'student'});}
  if(path==='/api/v1/teacher-information/documents/doc-1/review')return new Promise(resolve=>{resolveReview=()=>resolve(response({id:'doc-1',text:'旧教师私密审核文本',institution:'合成学校',official_url:'https://example.invalid',version:1,status:'reviewed'}));});
  if(path.startsWith('/api/v1/published-documents?'))return response([]);
  throw new Error('unexpected '+path);
 };
 let view;
 try{
  await act(async()=>{view=TestRenderer.create(React.createElement(TeacherDocuments));await tick()});
  await act(async()=>{input(view.root,'资料编号').props.onChange({target:{value:'doc-1'}})});
  await act(async()=>{formWith(view.root,'读取').props.onSubmit(event);await tick()});
  await act(async()=>{visibilityHandler();await tick()});
  assert.match(JSON.stringify(view.toJSON()),/正在前往登录/);
  assert.doesNotMatch(JSON.stringify(view.toJSON()),/上传并提取文字/);
  resolveReview();
  await act(async()=>{await tick()});
  assert.doesNotMatch(JSON.stringify(view.toJSON()),/旧教师私密审核文本|合成学校/);
 }finally{
  if(view)await act(async()=>view.unmount());
  if(oldDocument===undefined)delete globalThis.document;else globalThis.document=oldDocument;
  if(oldWindow===undefined)delete globalThis.window;else globalThis.window=oldWindow;
 }
});

after(()=>{delete globalThis.fetch});
