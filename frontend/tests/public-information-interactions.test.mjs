import {test,after} from 'node:test';
import assert from 'node:assert/strict';
import React,{act} from 'react';
import TestRenderer from 'react-test-renderer';
import {InformationPage} from '../src/PublicInformation.mjs';

globalThis.IS_REACT_ACT_ENVIRONMENT=true;
const response=(data,status=200)=>({status,ok:status>=200&&status<300,json:async()=>({code:status<300?'OK':'UNAUTHORIZED',data})});
const tick=()=>new Promise(resolve=>setTimeout(resolve,0));
const button=(root,label)=>root.findAllByType('button').find(item=>item.children.includes(label));

test('authenticated direct search records only the page count and shows the teacher-access notice',async()=>{
 const calls=[];
 globalThis.fetch=async(path,options={})=>{
  calls.push({path,options});
  if(path==='/api/v1/public-institutions')return response([]);
  if(path.startsWith('/api/v1/public-information?'))return response({items:[{information:{id:'notice-1',title:'合成招生通知',institution_name:'示例大学',college_names:[],body:'虚构内容'} ,matched_terms:[]}],next_cursor:''});
  if(path==='/api/v1/student-interactions/information-search')return response({recorded:true},201);
  throw new Error(`unexpected request: ${path}`);
 };
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(InformationPage));await tick()});
 assert.match(JSON.stringify(view.toJSON()),/登录学生完成直接检索时/);
 await act(async()=>{button(view.root,'直接检索').props.onClick();await tick();await tick()});
 const rendered=JSON.stringify(view.toJSON());
 assert.match(rendered,/授权教师/);
 assert.match(rendered,/检索词或筛选内容/);
 assert.match(rendered,/合成招生通知/);
 const telemetry=calls.find(call=>call.path==='/api/v1/student-interactions/information-search');
 assert.ok(telemetry);
 assert.equal(telemetry.options.credentials,'same-origin');
 assert.deepEqual(JSON.parse(telemetry.options.body),{result_count:1});
 assert.ok(telemetry.options.headers['Idempotency-Key']);
 assert.doesNotMatch(telemetry.options.body,/institution|college|expected_publish|query/);
 await act(async()=>view.unmount());
});

test('anonymous direct search stays usable when activity logging is denied',async()=>{
 globalThis.fetch=async(path)=>{
  if(path==='/api/v1/public-institutions')return response([]);
  if(path.startsWith('/api/v1/public-information?'))return response({items:[{information:{id:'notice-2',title:'公开样例结果',institution_name:'示例大学',college_names:[],body:'虚构内容'},matched_terms:[]}],next_cursor:''});
  if(path==='/api/v1/student-interactions/information-search')return response(null,401);
  throw new Error(`unexpected request: ${path}`);
 };
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(InformationPage));await tick()});
 await act(async()=>{button(view.root,'直接检索').props.onClick();await tick();await tick()});
 assert.match(JSON.stringify(view.toJSON()),/公开样例结果/);
 assert.doesNotMatch(JSON.stringify(view.toJSON()),/操作记录未能保存/);
 await act(async()=>view.unmount());
});

test('published program and mentor catalog shows provenance and direct source link',async()=>{
 const calls=[];
 globalThis.fetch=async(path)=>{
  calls.push(path);
  if(path==='/api/v1/public-institutions')return response([]);
  if(path==='/api/v1/public-catalog')return response([{id:'mentor-1',kind:'mentor',institution:'示例大学',college:'计算学院',name:'导师甲',summary:'公开研究方向',source_type:'public_case',source_title:'公开经验案例',source_url:'https://example.org/case'}]);
  throw new Error(`unexpected request: ${path}`);
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(InformationPage));await tick()});
 await act(async()=>{button(view.root,'项目与导师').props.onClick();await tick()});
 const rendered=JSON.stringify(view.toJSON());assert.match(rendered,/导师甲/);assert.match(rendered,/个人公开案例线索/);assert.match(rendered,/公开经验案例/);assert.ok(calls.includes('/api/v1/public-catalog'));
 await act(async()=>view.unmount());
});

after(()=>{delete globalThis.fetch;delete globalThis.IS_REACT_ACT_ENVIRONMENT;});
