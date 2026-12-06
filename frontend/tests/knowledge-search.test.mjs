import {test,after} from 'node:test';
import assert from 'node:assert/strict';
import React,{act} from 'react';
import TestRenderer from 'react-test-renderer';
import {KnowledgeSearch} from '../src/KnowledgeSearch.mjs';

globalThis.IS_REACT_ACT_ENVIRONMENT=true;
const tick=()=>new Promise(resolve=>setTimeout(resolve,0));
const reply=(body,status=200)=>({status,ok:status>=200&&status<300,json:async()=>body});
const submit=(root)=>root.findAllByType('form')[0].props.onSubmit({preventDefault(){}});
const input=(root)=>root.findAllByType('input').find(node=>node.props.type==='search');

async function type(root,value){
 await act(async()=>{input(root).props.onChange({target:{value}});await tick()});
}

test('default hybrid search sends one question and lists numbered citations',async()=>{
 const calls=[];
 globalThis.fetch=async(path,options={})=>{
  calls.push({path,options});
  return reply({code:'OK',data:{mode:'hybrid',citations:[
   {ordinal:1,chunk_id:'c-1',document_id:'d-1',title:'招生通知',heading_path:'面试安排',sequence:2,excerpt:'学院一般在九月组织线上面试。',start_char:10,end_char:30,score:0.447,retrievers:['keyword','vector']},
   {ordinal:2,chunk_id:'c-2',document_id:'d-1',title:'招生通知',heading_path:'材料提交',sequence:10,excerpt:'材料通过学院系统提交。',start_char:40,end_char:60,score:0.361,retrievers:['vector']},
  ]}});
 };
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(KnowledgeSearch));await tick()});
 let rendered=JSON.stringify(view.toJSON());
 assert.match(rendered,/检索问句会发送到课程提供的向量服务/);
 assert.match(rendered,/切换到关键词模式/);
 await type(view.root,'学院什么时候面试');
 await act(async()=>{submit(view.root);await tick();await tick()});
 const call=calls[0];
 assert.equal(call.path,'/api/v1/knowledge/search');
 assert.equal(call.options.credentials,'same-origin');
 assert.deepEqual(JSON.parse(call.options.body),{query:'学院什么时候面试',mode:'hybrid',top_k:4});
 rendered=JSON.stringify(view.toJSON());
 assert.match(rendered,/\[1\] 招生通知/);
 assert.match(rendered,/\[2\] 招生通知/);
 assert.match(rendered,/匹配度 0\.447/);
 assert.doesNotMatch(rendered,/来源：/);
 assert.doesNotMatch(call.options.body,/student/i);
 await act(async()=>view.unmount());
});

test('keyword mode keeps the question local and switches the request mode',async()=>{
 const calls=[];
 globalThis.fetch=async(path,options={})=>{
  calls.push({path,options});
  return reply({code:'OK',data:{mode:'keyword',citations:[]}});
 };
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(KnowledgeSearch));await tick()});
 const keywordRadio=view.root.findAllByType('input').find(node=>node.props.type==='radio'&&node.props.value==='keyword');
 await act(async()=>{keywordRadio.props.onChange();await tick()});
 assert.match(JSON.stringify(view.toJSON()),/不会外发/);
 assert.doesNotMatch(JSON.stringify(view.toJSON()),/发送到课程提供的向量服务/);
 await type(view.root,'申诉渠道');
 await act(async()=>{submit(view.root);await tick();await tick()});
 assert.equal(JSON.parse(calls[0].options.body).mode,'keyword');
 assert.match(JSON.stringify(view.toJSON()),/没有检索到可引用的资料片段/);
 await act(async()=>view.unmount());
});

test('a disabled vector backend explains the fallback and returns no invented scores',async()=>{
 globalThis.fetch=async()=>reply({code:'VECTOR_DISABLED',message:'vector disabled'},403);
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(KnowledgeSearch));await tick()});
 await type(view.root,'面试安排');
 await act(async()=>{submit(view.root);await tick();await tick()});
 const rendered=JSON.stringify(view.toJSON());
 assert.match(rendered,/向量检索当前未启用/);
 assert.match(rendered,/关键词模式/);
 assert.doesNotMatch(rendered,/knowledge-hit/);
 await act(async()=>view.unmount());
});

test('an unavailable vector service produces an actionable alert instead of fake results',async()=>{
 globalThis.fetch=async()=>reply({code:'DEPENDENCY_UNAVAILABLE',message:'qdrant down'},503);
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(KnowledgeSearch));await tick()});
 await type(view.root,'面试安排');
 await act(async()=>{submit(view.root);await tick();await tick()});
 const rendered=JSON.stringify(view.toJSON());
 assert.match(rendered,/向量服务暂时不可用/);
 assert.match(rendered,/替代分数/);
 await act(async()=>view.unmount());
});

after(()=>{delete globalThis.fetch;});
