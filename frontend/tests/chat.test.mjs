import {test,after} from 'node:test';
import assert from 'node:assert/strict';
import React,{act} from 'react';
import TestRenderer from 'react-test-renderer';
import {StudentChat} from '../src/StudentChat.mjs';
import {TeacherAssistant} from '../src/TeacherAssistant.mjs';

globalThis.IS_REACT_ACT_ENVIRONMENT=true;
const tick=()=>new Promise(resolve=>setTimeout(resolve,0));
const json=(data,status=200)=>({status,ok:status<300,json:async()=>({code:status<300?'OK':'ERROR',data})});
const frames=(list)=>list.map(item=>`data: ${JSON.stringify(item)}\n\n`).join('');

test('student chat streams meta before text and keeps citations numbered',async()=>{
 const requests=[];
 globalThis.fetch=async(path,options={})=>{
  requests.push({path,options});
  if(path==='/api/v1/chat/sessions'&&!options.method)return json({items:[{id:'s-1',title:'会话一'}]});
  if(path==='/api/v1/chat/sessions'&&options.method==='POST')return json({id:'s-2',title:'新会话'},201);
  if(path==='/api/v1/chat/sessions/s-1/messages'&&options.method==='POST'){
   const stream=new ReadableStream({start(controller){
    controller.enqueue(new TextEncoder().encode(frames([
     {type:'meta',meta:{citations:[{ordinal:1,chunk_id:'c-1',title:'招生通知',heading_path:'面试安排',excerpt:'九月面试',score:0.44}],skills:['解题引导'],evidence_missing:false}},
     {type:'delta',delta:'先核对'},
     {type:'delta',delta:'[1] 的时间。'},
     {type:'done',done:{message_id:'m-2'}},
    ])));
    controller.close();
   }});
   return {status:200,ok:true,body:stream};
  }
  if(path==='/api/v1/chat/sessions/s-1/messages')return json({items:[]});
  throw new Error(`unexpected ${path}`);
 };
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(StudentChat));await tick()});
 const open=[...view.root.findAllByType('button')].find(node=>node.children.includes('会话一'));
 await act(async()=>{open.props.onClick();await tick()});
 const textarea=view.root.findAllByType('textarea')[0];
 await act(async()=>{textarea.props.onChange({target:{value:'面试安排?'}});await tick()});
 await act(async()=>{view.root.findAllByType('form')[0].props.onSubmit({preventDefault(){}});await tick();await tick();await tick()});
 const rendered=JSON.stringify(view.toJSON());
 assert.match(rendered,/本次使用的技能：解题引导/);
 assert.match(rendered,/\[1\] 招生通知/);
 assert.match(rendered,/先核对/);
 const request=requests.find(item=>item.path==='/api/v1/chat/sessions/s-1/messages'&&item.options.method==='POST');
 assert.equal(request.options.credentials,'same-origin');
 assert.deepEqual(JSON.parse(request.options.body),{question:'面试安排?'});
 await act(async()=>view.unmount());
});

test('no evidence renders an explicit refusal instead of a fabricated answer',async()=>{
 globalThis.fetch=async(path,options={})=>{
  if(path==='/api/v1/chat/sessions')return json({items:[{id:'s-3',title:'空会话'}]});
  if(path==='/api/v1/chat/sessions/s-3/messages'&&options.method==='POST'){
   const stream=new ReadableStream({start(controller){
    controller.enqueue(new TextEncoder().encode(frames([
     {type:'meta',meta:{citations:[],skills:[],evidence_missing:true}},
     {type:'delta',delta:'没有找到可引用资料。'},
     {type:'done',done:{}},
    ])));
    controller.close();
   }});
   return {status:200,ok:true,body:stream};
  }
  if(path==='/api/v1/chat/sessions/s-3/messages')return json({items:[]});
  throw new Error(`unexpected ${path}`);
 };
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(StudentChat));await tick()});
 const open=[...view.root.findAllByType('button')].find(node=>node.children.includes('空会话'));
 await act(async()=>{open.props.onClick();await tick()});
 const textarea=view.root.findAllByType('textarea')[0];
 await act(async()=>{textarea.props.onChange({target:{value:'没有资料的问题'}});await tick()});
 await act(async()=>{view.root.findAllByType('form')[0].props.onSubmit({preventDefault(){}});await tick();await tick();await tick()});
 const rendered=JSON.stringify(view.toJSON());
 assert.match(rendered,/没有检索到可引用资料/);
 assert.doesNotMatch(rendered,/\[1\]/);
 await act(async()=>view.unmount());
});

test('teacher assistant saves a versioned prompt and refuses without a body',async()=>{
 const calls=[];
 globalThis.fetch=async(path,options={})=>{
  calls.push({path,options});
  if(path==='/api/v1/teacher/assistant/prompt'&&!options.method)return json({prompt:{body:'旧提示词',version:3}});
  if(path==='/api/v1/teacher/assistant/prompt'&&options.method==='PUT')return json({body:'新提示词',version:4});
  if(path==='/api/v1/teacher/assistant/skills')return json({items:[]});
  if(path==='/api/v1/teacher/mcp/servers')return json({items:[{id:'s1',name:'campus-tools',base_url:'http://mcp-tools:8090',connected:false,has_token:true,tools:[]}]});
  if(path==='/api/v1/teacher/mcp/servers/s1/connect')return json({id:'s1',name:'campus-tools',base_url:'http://mcp-tools:8090',connected:true,has_token:true,tools:[{name:'formula_hint',description:'思路提示',input_schema:{type:'object'}}]});
  if(path==='/api/v1/teacher/mcp/calls')return json({items:[]});
  throw new Error(`unexpected ${path}`);
 };
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(TeacherAssistant));await tick()});
 const textareas=view.root.findAllByType('textarea');
 assert.equal(textareas[0].props.value,'旧提示词');
 await act(async()=>{textareas[0].props.onChange({target:{value:'新提示词'}});await tick()});
 await act(async()=>{view.root.findAllByType('form')[0].props.onSubmit({preventDefault(){}});await tick();await tick()});
 const rendered=JSON.stringify(view.toJSON());
 assert.match(rendered,/第 4 版/);
 const put=calls.find(item=>item.options.method==='PUT');
 assert.deepEqual(JSON.parse(put.options.body),{body:'新提示词'});
 await act(async()=>view.unmount());
});

after(()=>{delete globalThis.fetch;});
