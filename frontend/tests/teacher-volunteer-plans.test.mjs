import {test,after} from 'node:test';
import assert from 'node:assert/strict';
import React,{act} from 'react';
import TestRenderer from 'react-test-renderer';
import {TeacherVolunteerPlans} from '../src/TeacherVolunteerPlans.mjs';

globalThis.IS_REACT_ACT_ENVIRONMENT=true;
const response=(data,status=200)=>({status,ok:status>=200&&status<300,json:async()=>({data})});
const tick=()=>new Promise(resolve=>setTimeout(resolve,0));
const button=(root,label)=>root.findAllByType('button').find(item=>item.children.includes(label));

test('teacher can inspect a submitted profile and its synthetic positioning evidence',async()=>{
 const requests=[];
 globalThis.fetch=async path=>{
  requests.push(path);
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({username:'teacher',role:'teacher'});
  if(path==='/api/v1/teacher/student-volunteer-plans')return response([]);
  if(path==='/api/v1/teacher/student-interactions')return response([{student_id:'student-1',event_type:'information_search_completed',result_count:3,created_at:'2026-11-21 04:00:00'}]);
  if(path==='/api/v1/teacher/student-profiles')return response([{id:'profile-1',student_id:'student-1',version:2,submitted_at:'2026-11-21 04:00:00',report_id:'report-1',profile:{institution:'合成大学',grade:3,major:'计算机',summary:'合成排名前10%',experiences:['合成课程项目'],preferences:['计算方向']}}]);
  if(path==='/api/v1/teacher/location-reports/report-1')return response({report:{summary:'演示报告摘要',status:'supported'},evidence:[{knowledge_id:'synthetic-knowledge-1',knowledge_version:1,excerpt:'虚构审核材料中的示例摘录。',locator:'课程准备/基础能力'}]});
  throw new Error(`unexpected request: ${path}`);
 };
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(TeacherVolunteerPlans));await tick()});
 assert.match(JSON.stringify(view.toJSON()),/合成大学/);
 assert.doesNotMatch(JSON.stringify(view.toJSON()),/虚构审核材料中的示例摘录/);
 await act(async()=>{button(view.root,'查看档案与定位依据').props.onClick();await tick()});
 const rendered=JSON.stringify(view.toJSON());
 assert.match(rendered,/演示报告摘要/);
 assert.match(rendered,/虚构审核材料中的示例摘录/);
 assert.match(rendered,/条目数量不是内部去向数据库覆盖率/);
 assert.match(rendered,/完成一次信息检索（本页返回 3 条）/);
 assert.ok(requests.includes('/api/v1/teacher/location-reports/report-1'));
 await act(async()=>view.unmount());
});

test('teacher positioning details show retryable failure and missing-report state',async()=>{
 globalThis.fetch=async path=>{
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({username:'teacher',role:'teacher'});
  if(path==='/api/v1/teacher/student-volunteer-plans')return response([]);
  if(path==='/api/v1/teacher/student-interactions')return response([]);
  if(path==='/api/v1/teacher/student-profiles')return response([
   {id:'profile-1',student_id:'student-1',version:1,profile:{institution:'合成大学',major:'计算机'}},
   {id:'profile-2',student_id:'student-2',version:1,profile:{institution:'示例大学',major:'材料科学'},report_id:'report-2'},
  ]);
  if(path==='/api/v1/teacher/location-reports/report-2')return response(null,503);
  throw new Error(`unexpected request: ${path}`);
 };
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(TeacherVolunteerPlans));await tick()});
 assert.match(JSON.stringify(view.toJSON()),/该档案还没有定位报告/);
 await act(async()=>{button(view.root,'查看档案与定位依据').props.onClick();await tick()});
 assert.match(JSON.stringify(view.toJSON()),/定位依据读取失败，请重试/);
 await act(async()=>view.unmount());
});

test('student account cannot load teacher positioning details',async()=>{
 const requests=[];
 globalThis.fetch=async path=>{
  requests.push(path);
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({username:'student',role:'student'});
  throw new Error(`unexpected request: ${path}`);
 };
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(TeacherVolunteerPlans));await tick()});
 assert.match(JSON.stringify(view.toJSON()),/当前账号无权查看学生方案、档案和操作记录/);
 assert.deepEqual(requests,['/api/v1/account-auth-mode','/api/v1/accounts/me']);
 await act(async()=>view.unmount());
});

test('workspace clears private data on visibility and ignores delayed prior-session details',async()=>{
 const oldDocument=globalThis.document,oldWindow=globalThis.window;
 let visibilityHandler,resolveDetail,accountChecks=0;
 globalThis.document={visibilityState:'visible',addEventListener:(name,handler)=>{if(name==='visibilitychange')visibilityHandler=handler;},removeEventListener:()=>{}};
 globalThis.window={addEventListener:()=>{},removeEventListener:()=>{}};
 globalThis.fetch=async path=>{
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me'){accountChecks++;return response({username:accountChecks===1?'teacher':'student',role:accountChecks===1?'teacher':'student'});}
  if(path==='/api/v1/teacher/student-volunteer-plans')return response([]);
  if(path==='/api/v1/teacher/student-interactions')return response([]);
  if(path==='/api/v1/teacher/student-profiles')return response([{id:'profile-1',student_id:'student-1',version:1,report_id:'report-1',profile:{institution:'旧会话大学',major:'计算机'}}]);
  if(path==='/api/v1/teacher/location-reports/report-1')return new Promise(resolve=>{resolveDetail=()=>resolve(response({report:{summary:'旧会话依据'},evidence:[]}));});
  throw new Error(`unexpected request: ${path}`);
 };
 let view;
 try{
  await act(async()=>{view=TestRenderer.create(React.createElement(TeacherVolunteerPlans));await tick()});
  assert.match(JSON.stringify(view.toJSON()),/旧会话大学/);
  await act(async()=>{button(view.root,'查看档案与定位依据').props.onClick();await tick()});
  await act(async()=>{visibilityHandler();await tick()});
  assert.match(JSON.stringify(view.toJSON()),/当前账号无权查看学生方案、档案和操作记录/);
  assert.doesNotMatch(JSON.stringify(view.toJSON()),/旧会话大学/);
  resolveDetail();
  await act(async()=>{await tick()});
  assert.doesNotMatch(JSON.stringify(view.toJSON()),/旧会话依据/);
 }finally{
  if(view)await act(async()=>view.unmount());
  if(oldDocument===undefined)delete globalThis.document;else globalThis.document=oldDocument;
  if(oldWindow===undefined)delete globalThis.window;else globalThis.window=oldWindow;
 }
});

after(()=>{delete globalThis.fetch});

test('student situation page shows drill progress before legacy plans',async()=>{
 globalThis.fetch=async path=>{
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({username:'teacher',role:'teacher'});
  if(path==='/api/v1/teacher/student-volunteer-plans')return response([]);
  if(path==='/api/v1/teacher/student-interactions')return response([]);
  if(path==='/api/v1/teacher/student-profiles')return response([]);
  if(path==='/api/v1/teacher/volunteer-overview')return response({summary:{students:1},students:[{student_id:'student-1',username:'demo01',name:'演示学生',institution:'北京交通大学',version:3,updated_at:'2026-12-05T02:28:52Z',qualification_confirmed:true,profile_complete:true,fee_paid:true,active_choices:1,choice_limit:3,accepted_institution:'',pending_notices:2,stage:'in_progress',stage_label:'填报中'}]});
  throw new Error(`unexpected request: ${path}`);
 };
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(TeacherVolunteerPlans));await tick()});
 const rendered=JSON.stringify(view.toJSON());
 assert.match(rendered,/推免演练进度/);
 assert.match(rendered,/demo01/);
 assert.match(rendered,/1\/3/);
 assert.match(rendered,/2 条/);
 assert.match(rendered,/填报中/);
 assert.match(rendered,/去数据后台查看单个学生的资格、志愿、通知与消息详情/);
 assert.doesNotMatch(rendered,/密码|password/);
 await act(async()=>view.unmount());
});

test('student situation page keeps working when overview is unavailable',async()=>{
 globalThis.fetch=async path=>{
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({username:'teacher',role:'teacher'});
  if(path==='/api/v1/teacher/student-volunteer-plans')return response([]);
  if(path==='/api/v1/teacher/student-interactions')return response([]);
  if(path==='/api/v1/teacher/student-profiles')return response([]);
  if(path==='/api/v1/teacher/volunteer-overview')return response(null,503);
  throw new Error(`unexpected request: ${path}`);
 };
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(TeacherVolunteerPlans));await tick()});
 const rendered=JSON.stringify(view.toJSON());
 assert.match(rendered,/暂时没有学生建立演练档案/);
 assert.doesNotMatch(rendered,/读取失败/);
 await act(async()=>view.unmount());
});
