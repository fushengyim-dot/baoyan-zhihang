import {test,after} from 'node:test';
import assert from 'node:assert/strict';
import React,{act} from 'react';
import TestRenderer from 'react-test-renderer';
import {N3Demo} from '../src/N3Demo.mjs';

globalThis.IS_REACT_ACT_ENVIRONMENT=true;
const response=(data,status=200)=>({status,ok:status>=200&&status<300,json:async()=>({data})});
const tick=()=>new Promise(resolve=>setTimeout(resolve,0));
const input=(root,label)=>root.findAllByType('label').find(x=>x.children[0]===label).findByType('input');
const textarea=(root,label)=>root.findAllByType('label').find(x=>x.children[0]===label).findByType('textarea');
const button=(root,label)=>root.findAllByType('button').find(x=>x.children.includes(label));
const submit=(root,label)=>root.findAllByType('form').find(x=>x.findAllByType('button').some(b=>b.children.includes(label)));
const text=root=>JSON.stringify(root.toJSON());
const event={preventDefault(){}};
async function fillValidProfile(view){
 await act(async()=>{
  input(view.root,'本科院校').props.onChange({target:{value:'示例本科院校'}});
  input(view.root,'年级').props.onChange({target:{value:'3'}});
  input(view.root,'专业').props.onChange({target:{value:'计算机'}});
  input(view.root,'成绩 / 排名概况').props.onChange({target:{value:'合成成绩概况'}});
 });
}

test('account login, cancellation of deletion, and logout clear private inputs',async()=>{
 const calls=[];let loginAs='alice';
 globalThis.window={confirm:()=>false};
 globalThis.fetch=async(path,opts)=>{
  calls.push({path,method:opts.method,body:opts.body});
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me'&&opts.method==='GET')return response(null,401);
  if(path==='/api/v1/sessions')return response({id:`student-${loginAs}`,username:loginAs,role:'student'});
  if(path==='/api/v1/sessions/current')return response(null);
  if(path==='/api/v1/student-profiles/me')return response({institution:'alice的本科院校',grade:3,major:'计算机',summary:'alice的档案',experiences:[],preferences:[]});
  if(path==='/api/v1/location-reports/me')return response({summary:'alice的定位结果'});
  throw new Error('unexpected request');
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(N3Demo));await tick()});
 assert.match(text(view),/账号登录/);
 assert.match(text(view),/仅用于本地课程演示/);
 assert.match(text(view),/学生：demo01 \/ Demo123456789012/);
 assert.match(text(view),/教师：demo02 \/ Teacher123456789012/);
 await act(async()=>{input(view.root,'用户名').props.onChange({target:{value:'alice'}});input(view.root,'密码').props.onChange({target:{value:'example-password-123'}})});
 await act(async()=>{submit(view.root,'登录').props.onSubmit(event);await tick()});
 assert.match(text(view),/当前账号：alice/);
 await act(async()=>{button(view.root,'读取已保存档案和最近定位结果').props.onClick();await tick();await tick()});
 assert.equal(input(view.root,'本科院校').props.value,'alice的本科院校');
 assert.match(text(view),/alice的定位结果/);
 await act(async()=>{input(view.root,'删除账号密码').props.onChange({target:{value:'example-password-123'}})});
 await act(async()=>{submit(view.root,'删除账号').props.onSubmit(event);await tick()});
 assert.equal(calls.filter(c=>c.path==='/api/v1/accounts/me'&&c.method==='DELETE').length,0);
 await act(async()=>{button(view.root,'退出登录').props.onClick();await tick()});
 assert.match(text(view),/已退出登录/);
 assert.equal(input(view.root,'密码').props.value,'');
 assert.doesNotMatch(text(view),/alice的本科院校|alice的定位结果/);
 loginAs='bob';
 await act(async()=>{input(view.root,'用户名').props.onChange({target:{value:'bob'}});input(view.root,'密码').props.onChange({target:{value:'example-password-456'}})});
 await act(async()=>{submit(view.root,'登录').props.onSubmit(event);await tick()});
 assert.match(text(view),/当前账号：bob/);
 assert.equal(input(view.root,'本科院校').props.value,'');
 assert.doesNotMatch(text(view),/alice的本科院校|alice的定位结果/);
 await act(async()=>view.unmount());
});

test('a late restore response cannot repopulate private data after logout',async()=>{
 let resolveProfile;
 globalThis.fetch=async(path,opts)=>{
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({id:'student-id',username:'alice',role:'student'});
  if(path==='/api/v1/student-profiles/me')return new Promise(resolve=>{resolveProfile=resolve});
  if(path==='/api/v1/sessions/current')return response(null);
  throw new Error(`unexpected request: ${path}`);
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(N3Demo));await tick()});
 await act(async()=>{button(view.root,'读取已保存档案和最近定位结果').props.onClick();await tick()});
 await act(async()=>{button(view.root,'退出登录').props.onClick();await tick()});
 assert.match(text(view),/账号登录/);
 await act(async()=>{resolveProfile(response({institution:'alice的私密档案',grade:3,major:'计算机',summary:'私密成绩',experiences:[],preferences:[]}));await tick();await tick()});
 assert.match(text(view),/账号登录/);
 assert.doesNotMatch(text(view),/alice的私密档案|私密成绩/);
 await act(async()=>view.unmount());
});

test('student registration action sends only the registration request',async()=>{
 const calls=[];
 globalThis.fetch=async(path,opts)=>{
  calls.push({path,method:opts.method});
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response(null,401);
  if(path==='/api/v1/accounts'&&opts.method==='POST')return response({message:'注册请求已接收。'});
  throw new Error('unexpected request');
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(N3Demo));await tick()});
 await act(async()=>{input(view.root,'用户名').props.onChange({target:{value:'student-new'}});input(view.root,'密码').props.onChange({target:{value:'synthetic-password-123'}})});
 const register=button(view.root,'注册学生账号');
 assert.equal(register.props.type,'button');
 await act(async()=>{register.props.onClick(event);await tick()});
 assert.deepEqual(calls.filter(call=>call.method==='POST').map(call=>call.path),['/api/v1/accounts']);
 assert.match(text(view),/注册请求已接收/);
 await act(async()=>view.unmount());
});

test('student profile uses manual bounded fields and explains teacher visibility',async()=>{
 globalThis.fetch=async(path,opts)=>{
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me'&&opts.method==='GET')return response({id:'student-id',username:'alice',role:'student'});
  throw new Error('unexpected request');
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(N3Demo));await tick()});
 assert.equal(input(view.root,'本科院校').props.type,'text');
 assert.equal(input(view.root,'年级').props.type,'number');
 assert.equal(input(view.root,'专业').props.type,'text');
 assert.equal(input(view.root,'成绩 / 排名概况').props.type,'text');
 assert.ok(textarea(view.root,'经历（可选，每行一条，最多8条）'));
 assert.ok(textarea(view.root,'升学偏好（可选，每行一条，最多8条）'));
 assert.equal(view.root.findAllByType('input').some(x=>x.props.type==='file'),false);
 assert.match(text(view),/授权教师查看/);
 assert.match(text(view),/操作记录不保存档案正文、检索词或筛选内容/);
 await act(async()=>view.unmount());
});

test('profile entry keeps over-limit experience lines and explains validation before saving',async()=>{
 const calls=[];
 globalThis.fetch=async(path,opts)=>{
  calls.push({path,method:opts.method});
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({id:'student-id',username:'alice',role:'student'});
  throw new Error(`unexpected request: ${path}`);
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(N3Demo));await tick()});
 const entries=Array.from({length:9},(_,index)=>`经历${index+1}`).join('\n');
 await fillValidProfile(view);
 await act(async()=>textarea(view.root,'经历（可选，每行一条，最多8条）').props.onChange({target:{value:entries}}));
 await act(async()=>{submit(view.root,'提交档案并生成定位报告').props.onSubmit(event);await tick()});
 assert.equal(textarea(view.root,'经历（可选，每行一条，最多8条）').props.value,entries);
 assert.match(text(view),/经历最多填写8条/);
 assert.equal(calls.some(call=>call.path==='/api/v1/student-profiles'),false);
 await act(async()=>view.unmount());
});

test('student report shows the approved caveat without the teacher evidence-shortage diagnosis',async()=>{
 const summary='已生成大体区间参考，请结合个人情况综合判断。仅代表大体区间，具体去向还需考量个人能力等其他因素，仅作参考';
 globalThis.fetch=async(path,opts)=>{
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({id:'student-id',username:'alice',role:'student'});
  if(path==='/api/v1/student-profiles'&&opts.method==='POST')return response({id:'profile-1',version:1},201);
  if(path==='/api/v1/location-reports'&&opts.method==='POST')return response({id:'report-1',version:1},201);
  if(path==='/api/v1/location-reports/report-1')return response({summary});
  throw new Error(`unexpected request: ${path}`);
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(N3Demo));await tick()});
 await fillValidProfile(view);
 await act(async()=>{submit(view.root,'提交档案并生成定位报告').props.onSubmit(event);await tick();await tick()});
 assert.match(text(view),/仅代表大体区间，具体去向还需考量个人能力等其他因素，仅作参考/);
 assert.doesNotMatch(text(view),/依据不足|insufficient_basis/);
 await act(async()=>view.unmount());
});

test('student can restore own saved profile and latest sanitized positioning summary on demand',async()=>{
 const calls=[];
 const summary='冲稳保估算结果。仅代表大体区间，具体去向还需考量个人能力等其他因素，仅作参考';
 globalThis.fetch=async(path,opts)=>{
  calls.push({path,method:opts.method});
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({id:'student-id',username:'alice',role:'student'});
  if(path==='/api/v1/student-profiles/me')return response({institution:'保存的本科院校',grade:4,major:'保存的专业',summary:'保存的成绩概况',experiences:['项目经历'],preferences:['目标方向']});
  if(path==='/api/v1/location-reports/me')return response({summary});
  throw new Error(`unexpected request: ${path}`);
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(N3Demo));await tick()});
 assert.equal(calls.some(call=>call.path==='/api/v1/student-profiles/me'),false,'restore is user-triggered, not an automatic login request');
 await act(async()=>{button(view.root,'读取已保存档案和最近定位结果').props.onClick();await tick();await tick()});
 assert.equal(input(view.root,'本科院校').props.value,'保存的本科院校');
 assert.equal(input(view.root,'专业').props.value,'保存的专业');
 assert.match(text(view),/项目经历/);
 assert.match(text(view),/已恢复最近保存的档案和定位结果/);
 assert.match(text(view),/仅代表大体区间，具体去向还需考量个人能力等其他因素，仅作参考/);
 assert.doesNotMatch(text(view),/insufficient_basis|teacher-only/);
 assert.equal(calls.filter(call=>call.path==='/api/v1/location-reports/me').length,1);
 await act(async()=>view.unmount());
});

test('restoring a saved profile handles a missing report as an empty state',async()=>{
 globalThis.fetch=async(path,opts)=>{
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({id:'student-id',username:'alice',role:'student'});
  if(path==='/api/v1/student-profiles/me')return response({institution:'保存的本科院校',grade:3,major:'计算机',summary:'成绩概况',experiences:[],preferences:[]});
  if(path==='/api/v1/location-reports/me')return response(null,404);
  throw new Error(`unexpected request: ${path}`);
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(N3Demo));await tick()});
 await act(async()=>{button(view.root,'读取已保存档案和最近定位结果').props.onClick();await tick();await tick()});
 assert.match(text(view),/已恢复最近保存的档案；目前还没有定位报告/);
 await act(async()=>view.unmount());
});

test('report retry reuses the report request and does not save a second profile version',async()=>{
 const calls=[];let reportAttempts=0;
 const summary='定位结果已生成。仅代表大体区间，具体去向还需考量个人能力等其他因素，仅作参考';
 globalThis.fetch=async(path,opts)=>{
  calls.push({path,method:opts.method,headers:opts.headers});
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({id:'student-id',username:'alice',role:'student'});
  if(path==='/api/v1/student-profiles'&&opts.method==='POST')return response({id:'profile-1',version:1},201);
  if(path==='/api/v1/location-reports'&&opts.method==='POST'){
   reportAttempts++;
   if(reportAttempts===1)return response(null,503);
   return response({id:'report-retried',version:1},201);
  }
  if(path==='/api/v1/location-reports/report-retried')return response({summary});
  throw new Error(`unexpected request: ${path}`);
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(N3Demo));await tick()});
 await fillValidProfile(view);
 await act(async()=>{submit(view.root,'提交档案并生成定位报告').props.onSubmit(event);await tick();await tick()});
 assert.match(text(view),/档案已保存，但定位报告生成或读取失败/);
 assert.ok(button(view.root,'重试定位报告'));
 assert.equal(button(view.root,'档案已保存，请先重试定位报告').props.disabled,true);
 await act(async()=>{button(view.root,'重试定位报告').props.onClick();await tick();await tick()});
 assert.match(text(view),/定位结果已生成/);
 assert.equal(calls.filter(call=>call.path==='/api/v1/student-profiles'&&call.method==='POST').length,1);
 const reportCalls=calls.filter(call=>call.path==='/api/v1/location-reports'&&call.method==='POST');
 assert.equal(reportCalls.length,2);
 assert.equal(reportCalls[0].headers['Idempotency-Key'],reportCalls[1].headers['Idempotency-Key']);
 await act(async()=>view.unmount());
});

test('password change revokes the visible session and clears both password inputs',async()=>{
 const calls=[];
 globalThis.fetch=async(path,opts)=>{
  calls.push({path,method:opts.method,body:opts.body});
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me'&&opts.method==='GET')return response({id:'student-id',username:'alice',role:'student'});
  if(path==='/api/v1/accounts/me/password'&&opts.method==='PUT')return response(null);
  throw new Error('unexpected request');
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(N3Demo));await tick()});
 await act(async()=>{input(view.root,'当前密码').props.onChange({target:{value:'old-password-12345'}});input(view.root,'新密码').props.onChange({target:{value:'new-password-67890'}})});
 await act(async()=>{submit(view.root,'修改密码').props.onSubmit(event);await tick()});
 assert.deepEqual(JSON.parse(calls.find(c=>c.path==='/api/v1/accounts/me/password').body),{current_password:'old-password-12345',new_password:'new-password-67890'});
 assert.match(text(view),/密码已修改，请重新登录/);
 assert.match(text(view),/账号登录/);
 assert.equal(input(view.root,'密码').props.value,'');
 await act(async()=>view.unmount());
});

test('failed password change keeps the current account and clears sensitive inputs',async()=>{
 globalThis.fetch=async(path,opts)=>{
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me'&&opts.method==='GET')return response({id:'student-id',username:'alice',role:'student'});
  if(path==='/api/v1/accounts/me/password'&&opts.method==='PUT')return response(null,401);
  throw new Error('unexpected request');
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(N3Demo));await tick()});
 await act(async()=>{input(view.root,'当前密码').props.onChange({target:{value:'wrong-current-password'}});input(view.root,'新密码').props.onChange({target:{value:'candidate-new-password'}})});
 await act(async()=>{submit(view.root,'修改密码').props.onSubmit(event);await tick()});
 assert.match(text(view),/修改密码失败，请检查输入/);
 assert.match(text(view),/当前账号：alice/);
 assert.equal(input(view.root,'当前密码').props.value,'');
 assert.equal(input(view.root,'新密码').props.value,'');
 await act(async()=>view.unmount());
});

test('teacher session uses teacher view and deletion sends the separate password',async()=>{
 const calls=[];globalThis.window={confirm:()=>true};
 globalThis.fetch=async(path,opts)=>{
  calls.push({path,method:opts.method,body:opts.body});
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me'&&opts.method==='GET')return response({id:'teacher-id',username:'teacher',role:'teacher'});
  if(path==='/api/v1/accounts/me'&&opts.method==='DELETE')return response(null);
  throw new Error('unexpected request');
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(N3Demo));await tick()});
 assert.ok(button(view.root,'查看已提交合成档案'));
 await act(async()=>{input(view.root,'当前密码').props.onChange({target:{value:'different-password'}});input(view.root,'删除账号密码').props.onChange({target:{value:'delete-password-123'}})});
 await act(async()=>{submit(view.root,'删除账号').props.onSubmit(event);await tick()});
 assert.deepEqual(JSON.parse(calls.find(c=>c.method==='DELETE').body),{password:'delete-password-123'});
 assert.match(text(view),/账号已删除/);assert.match(text(view),/账号登录/);
 await act(async()=>view.unmount());
});

test('session lookup failure shows service unavailable instead of login',async()=>{
 globalThis.fetch=async(path)=>path==='/api/v1/account-auth-mode'?response({mode:'account'}):response(null,503);
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(N3Demo));await tick()});
 assert.match(text(view),/登录服务暂不可用/);
 assert.doesNotMatch(text(view),/账号登录/);
 await act(async()=>view.unmount());
});

test('login is hidden until session restoration finishes',async()=>{
 let resolveSession;
 globalThis.fetch=async(path)=>path==='/api/v1/account-auth-mode'?response({mode:'account'}):new Promise(resolve=>{resolveSession=resolve});
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(N3Demo));await tick()});
 assert.match(text(view),/正在检查登录方式/);assert.doesNotMatch(text(view),/账号登录/);
 await act(async()=>{resolveSession(response({id:'teacher-id',username:'teacher',role:'teacher'}));await tick()});
 assert.match(text(view),/当前账号：teacher/);assert.doesNotMatch(text(view),/账号登录/);
 await act(async()=>view.unmount());
});

test('login distinguishes service failure from invalid credentials',async()=>{
 let status=503;
 globalThis.fetch=async(path)=>path==='/api/v1/account-auth-mode'?response({mode:'account'}):path==='/api/v1/accounts/me'?response(null,401):response(null,status);
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(N3Demo));await tick()});
 await act(async()=>{input(view.root,'用户名').props.onChange({target:{value:'alice'}});input(view.root,'密码').props.onChange({target:{value:'test-password-12345'}})});
 await act(async()=>{submit(view.root,'登录').props.onSubmit(event);await tick()});
 assert.match(text(view),/服务暂不可用/);assert.doesNotMatch(text(view),/检查账号或密码/);
 status=401;await act(async()=>{input(view.root,'密码').props.onChange({target:{value:'test-password-12345'}})});
 await act(async()=>{submit(view.root,'登录').props.onSubmit(event);await tick()});
 assert.match(text(view),/检查账号或密码/);assert.doesNotMatch(text(view),/服务暂不可用/);
 await act(async()=>view.unmount());
});

test('late teacher response after logout does not reveal prior records',async()=>{
 let resolveRecords;
 globalThis.fetch=async(path)=>{
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({id:'teacher-id',username:'teacher',role:'teacher'});
  if(path==='/api/v1/teacher/student-profiles')return new Promise(resolve=>{resolveRecords=resolve});
  if(path==='/api/v1/sessions/current')return response(null);
  if(path==='/api/v1/sessions')return response({id:'teacher-2',username:'teacher2',role:'teacher'});
  throw new Error('unexpected request');
 };
 let view;await act(async()=>{view=TestRenderer.create(React.createElement(N3Demo));await tick()});
 await act(async()=>{button(view.root,'查看已提交合成档案').props.onClick();await tick()});
 await act(async()=>{button(view.root,'退出登录').props.onClick();await tick()});
 await act(async()=>{resolveRecords(response([{id:'record',student_id:'private-student',version:1}]));await tick()});
 assert.doesNotMatch(text(view),/private-student/);assert.match(text(view),/账号登录/);
 await act(async()=>{input(view.root,'用户名').props.onChange({target:{value:'teacher2'}});input(view.root,'密码').props.onChange({target:{value:'synthetic-password'}})});
 await act(async()=>{submit(view.root,'登录').props.onSubmit(event);await tick()});
 assert.match(text(view),/teacher2/);assert.doesNotMatch(text(view),/private-student/);
 await act(async()=>view.unmount());
});
after(()=>{delete globalThis.window;delete globalThis.fetch;delete globalThis.IS_REACT_ACT_ENVIRONMENT});
