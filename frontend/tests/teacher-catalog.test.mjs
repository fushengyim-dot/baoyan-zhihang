import {test,after} from 'node:test';
import assert from 'node:assert/strict';
import React,{act} from 'react';
import TestRenderer from 'react-test-renderer';
import {TeacherCatalog} from '../src/TeacherCatalog.mjs';
globalThis.IS_REACT_ACT_ENVIRONMENT=true;
const tick=()=>new Promise(resolve=>setTimeout(resolve,0));
const response=(data,status=200,code=status===201?'CREATED':'OK')=>({ok:status>=200&&status<300,status,json:async()=>({code,data})});
const button=(root,label)=>root.findAllByType('button').find(item=>item.children.includes(label));
const labeled=(root,label,type)=>root.findAllByType('label').find(item=>item.children[0]===label).findByType(type);
test('teacher catalog creates a draft and publishes with an explicit action',async()=>{
 let record=null;const keys=[];
 globalThis.fetch=async(path,options={})=>{
  if(path==='/api/v1/accounts/me')return response({username:'teacher',role:'teacher'});
  if(path==='/api/v1/teacher/catalog'&&options.method==='GET')return response(record?[record]:[]);
  if(path==='/api/v1/teacher/catalog'&&options.method==='POST'){keys.push(options.headers['Idempotency-Key']);record={id:'00000000-0000-4000-8000-000000000001',kind:'mentor',institution:'示例大学',college:'计算学院',name:'导师甲',summary:'公开方向',source_type:'official',source_title:'院系网页',source_url:'https://example.edu/a',status:'draft',version:1};return response(record,201,'CREATED')}
  if(path.endsWith('/publish')){record={...record,status:'published',version:2};return response(record)}
  throw new Error(`unexpected request ${path} ${options.method||'GET'}`);
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(TeacherCatalog));await tick()});
 await act(async()=>{labeled(view.root,'所属院校','input').props.onChange({target:{value:'示例大学'}});labeled(view.root,'名称','input').props.onChange({target:{value:'导师甲'}});labeled(view.root,'资料摘要','textarea').props.onChange({target:{value:'公开方向'}});labeled(view.root,'来源名称','input').props.onChange({target:{value:'院系网页'}});labeled(view.root,'来源链接（HTTPS）','input').props.onChange({target:{value:'https://example.edu/a'}})});
 await act(async()=>{view.root.findByType('form').props.onSubmit({preventDefault(){}});await tick()});
 assert.equal(keys.length,1);assert.match(JSON.stringify(view.toJSON()),/学生端暂不可见/);
 await act(async()=>{button(view.root,'审核并发布').props.onClick();await tick()});
 assert.match(JSON.stringify(view.toJSON()),/已发布到学生可见目录/);assert.match(JSON.stringify(view.toJSON()),/院系网页/);
 await act(async()=>view.unmount());
});
test('student identity cannot load teacher catalog controls',async()=>{
 let catalogCalls=0;globalThis.fetch=async path=>{if(path==='/api/v1/accounts/me')return response({username:'student',role:'student'});catalogCalls++;return response([])};
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(TeacherCatalog));await tick()});assert.match(JSON.stringify(view.toJSON()),/正在前往登录/);assert.equal(catalogCalls,0);await act(async()=>view.unmount());
});
after(()=>{delete globalThis.fetch});
