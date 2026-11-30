import {test,after} from 'node:test';
import assert from 'node:assert/strict';
import React,{act} from 'react';
import TestRenderer from 'react-test-renderer';
import {InformationPage} from '../src/PublicInformation.mjs';

globalThis.IS_REACT_ACT_ENVIRONMENT=true;
const response=data=>({status:200,ok:true,json:async()=>({code:'OK',data})});
const tick=()=>new Promise(resolve=>setTimeout(resolve,0));
const button=(root,label)=>root.findAllByType('button').find(item=>item.children.includes(label));

const institution={id:'20000000-0000-4000-8000-000000000004',name:'北京大学',aliases:['北大'],region:'北京',description:'真实院校种子',colleges:['计算机学院'],admission_entries:[]};
const entries=[{id:'30000000-0000-4000-8000-000000000011',title:'2026 年接收推免生章程',source_title:'北大计算机学院研究生招生',source_url:'https://cs.pku.edu.cn/zsxx/yjszs.htm',verified_at:'2026-11-14',status:'closed'}];
const colleges=[{id:'40000000-0000-4000-8000-000000000001',name:'计算机学院',year:2027,entries}];

test('院校 → 学院 → 条目三级下钻，截止条目显示报名已截止并保留来源链接',async()=>{
 const calls=[];
 globalThis.fetch=async path=>{
  calls.push(path);
  if(path==='/api/v1/public-institutions')return response([institution]);
  if(path==='/api/v1/public-institutions/'+institution.id)return response(institution);
  if(path==='/api/v1/public-institutions/'+institution.id+'/colleges')return response(colleges);
  if(path==='/api/v1/public-institutions/'+institution.id+'/colleges/'+colleges[0].id+'/entries')return response(entries);
  throw new Error('unexpected '+path);
 };
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(InformationPage));await tick();});
 await act(async()=>{button(view.root,'北京大学').props.onClick();await tick();await tick();});
 assert.match(JSON.stringify(view.toJSON()),/计算机学院/);
 assert.match(JSON.stringify(view.toJSON()),/2027 年 · 1 条招生信息/);
 await act(async()=>{button(view.root,'计算机学院').props.onClick();await tick();await tick();});
 const rendered=JSON.stringify(view.toJSON());
 assert.match(rendered,/2026 年接收推免生章程/);
 assert.match(rendered,/本年度报名已截止/);
 assert.match(rendered,new RegExp(entries[0].source_url.replace(/[.*+?^${}()|[\]\\]/g,'\\$&')));
 assert.ok(calls.includes('/api/v1/public-institutions/'+institution.id+'/colleges/'+colleges[0].id+'/entries'));
 await act(async()=>view.unmount());
});

after(()=>{delete globalThis.fetch;delete globalThis.IS_REACT_ACT_ENVIRONMENT;});
