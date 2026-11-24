import React from 'react';
import TestRenderer,{act} from 'react-test-renderer';
import assert from 'node:assert/strict';
import {test,after} from 'node:test';
import {TeacherAssistant} from '../src/TeacherAssistant.mjs';

const tick=()=>new Promise(resolve=>setTimeout(resolve,0));
const json=body=>({ok:true,status:200,json:async()=>({code:'OK',data:body})});

test('teacher connects a tool server, sees its tools, and disconnects it',async()=>{
 const calls=[];
 let server={id:'s1',name:'campus-tools',base_url:'http://mcp-tools:8090',connected:false,has_token:true,tools:[]};
 globalThis.fetch=async(path,options={})=>{
  calls.push({path,options});
  if(path==='/api/v1/teacher/assistant/prompt')return json({prompt:null});
  if(path==='/api/v1/teacher/assistant/skills')return json({items:[]});
  if(path==='/api/v1/teacher/mcp/servers'&&options.method==='POST')return {ok:true,status:201,json:async()=>({code:'OK',data:{...server,id:'s2',name:JSON.parse(options.body).name}})};
  if(path==='/api/v1/teacher/mcp/servers'&&!options.method)return json({items:[server]});
  if(path==='/api/v1/teacher/mcp/servers/s1/connect'){server={...server,connected:true,tools:[{name:'formula_hint',description:'思路提示'},{name:'unit_convert',description:'单位换算'}]};return json(server);}
  if(path==='/api/v1/teacher/mcp/servers/s1/disconnect'){server={...server,connected:false,tools:[]};return json(server);}
  if(path==='/api/v1/teacher/mcp/calls')return json({items:[]});
  throw new Error(`unexpected ${path}`);
 };
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(TeacherAssistant));await tick()});
 let rendered=JSON.stringify(view.toJSON());
 assert.match(rendered,/未连接/);
 assert.match(rendered,/令牌已配置/);
 const buttons=view.root.findAllByType('button');
 const connect=buttons.find(item=>item.props.children==='连接');
 await act(async()=>{connect.props.onClick();await tick()});
 rendered=JSON.stringify(view.toJSON());
 assert.match(rendered,/已连接/);
 assert.match(rendered,/formula_hint/);
 const disconnect=view.root.findAllByType('button').find(item=>item.props.children==='断开');
 await act(async()=>{disconnect.props.onClick();await tick()});
 rendered=JSON.stringify(view.toJSON());
 assert.match(rendered,/未连接/);
 assert.doesNotMatch(rendered,/思路提示/);
 await act(async()=>view.unmount());
});

test('teacher sees a clear error when a tool server cannot connect',async()=>{
 globalThis.fetch=async(path,options={})=>{
  if(path==='/api/v1/teacher/assistant/prompt')return json({prompt:null});
  if(path==='/api/v1/teacher/assistant/skills')return json({items:[]});
  if(path==='/api/v1/teacher/mcp/servers'&&!options.method)return json({items:[{id:'s1',name:'campus-tools',base_url:'http://mcp-tools:8090',connected:false,has_token:true,tools:[]}]});
  if(path==='/api/v1/teacher/mcp/servers/s1/connect')return {ok:false,status:502,json:async()=>({code:'DEPENDENCY_UNAVAILABLE',data:null})};
  if(path==='/api/v1/teacher/mcp/calls')return json({items:[]});
  throw new Error(`unexpected ${path}`);
 };
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(TeacherAssistant));await tick()});
 const connect=view.root.findAllByType('button').find(item=>item.props.children==='连接');
 await act(async()=>{connect.props.onClick();await tick()});
 const rendered=JSON.stringify(view.toJSON());
 assert.match(rendered,/握手或工具发现未通过/);
 assert.match(rendered,/未连接/);
 await act(async()=>view.unmount());
});

after(()=>{delete globalThis.fetch;});
