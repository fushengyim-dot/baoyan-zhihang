import {test,after} from 'node:test';
import assert from 'node:assert/strict';
import React,{act} from 'react';
import TestRenderer from 'react-test-renderer';
import {N3Demo} from '../src/N3Demo.mjs';

globalThis.IS_REACT_ACT_ENVIRONMENT=true;
const response=(data,status=200)=>({status,ok:status>=200&&status<300,json:async()=>({data})});
const tick=()=>new Promise(resolve=>setTimeout(resolve,0));
const button=(root,label)=>root.findAllByType('button').find(item=>item.children.includes(label));
const input=(root,label)=>root.findAllByType('label').find(x=>x.children[0]===label).findByType('input');
const text=root=>JSON.stringify(root.toJSON());

async function loggedInView(){
 globalThis.fetch=async path=>{
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({id:'student-1',username:'alice',role:'student'});
  throw new Error('unexpected '+path);
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(N3Demo));await tick()});
 return view;
}

test('定位页按六段组织问卷，每段可单独保存并标记完成',async()=>{
 const view=await loggedInView();
 const rendered=text(view);
 for(const segment of ['基本信息','学业成绩','科研经历','竞赛与荣誉','目标院校','时间规划']){
  assert.match(rendered,new RegExp(segment),`缺少段：${segment}`);
 }
 assert.ok(button(view.root,'保存本段'),'缺少分段保存按钮');
 await act(async()=>{input(view.root,'本科院校').props.onChange({target:{value:'示例本科院校'}});input(view.root,'专业').props.onChange({target:{value:'计算机'}});});
 await act(async()=>button(view.root,'保存本段').props.onClick());
 assert.match(text(view),/已完成/);
 await act(async()=>view.unmount());
});

after(()=>{delete globalThis.fetch;delete globalThis.IS_REACT_ACT_ENVIRONMENT;});
