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

const baseFetch=handler=>async(path,options={})=>{
 if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
 if(path==='/api/v1/accounts/me')return response({id:'student-1',role:'student'});
 if(path==='/api/v1/student-volunteer-plans/me'&&options.method==='GET')return response(null,404);
 return handler(path,options);
};

test('第四个平行志愿在前端就被挡下，并提示官方上限',async()=>{
 globalThis.fetch=baseFetch(async()=>{throw new Error('unexpected write');});
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(VolunteerSimulation));await tick()});
 for(const name of ['东南大学','北京大学','上海交通大学','北京交通大学']){
  await act(async()=>{
   input(view.root,'院校').props.onChange({target:{value:name}});
   input(view.root,'专业 / 项目').props.onChange({target:{value:'计算机科学与技术'}});
  });
  await act(async()=>submit(view.root,'加入志愿').props.onSubmit(formEvent));
 }
 const rendered=JSON.stringify(view.toJSON());
 assert.match(rendered,/最多 3 个平行志愿/);
 assert.equal(view.root.findAllByType('ol')[0].children.length,3);
 await act(async()=>view.unmount());
});

test('提交后 48 小时锁定：写入被拒时页面显示解锁时间并转为只读',async()=>{
 const until=new Date(Date.now()+48*3600*1000).toISOString();
 globalThis.fetch=baseFetch(async(path,options)=>{
  if(path==='/api/v1/student-volunteer-plans/me'&&options.method==='PUT')return response({lock_until:until},409);
  throw new Error(`unexpected request: ${path}`);
 });
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(VolunteerSimulation));await tick()});
 await act(async()=>{
  input(view.root,'院校').props.onChange({target:{value:'东南大学'}});
  input(view.root,'专业 / 项目').props.onChange({target:{value:'计算机科学与技术'}});
 });
 await act(async()=>submit(view.root,'加入志愿').props.onSubmit(formEvent));
 await act(async()=>{button(view.root,'保存方案').props.onClick(formEvent);await tick()});
 const rendered=JSON.stringify(view.toJSON());
 assert.match(rendered,/48 小时锁定期内不能修改/);
 assert.match(rendered,/解锁时间/);
 assert.equal(button(view.root,'加入志愿')?.props.disabled,true);
 await act(async()=>view.unmount());
});

after(()=>{delete globalThis.fetch;delete globalThis.IS_REACT_ACT_ENVIRONMENT;});
