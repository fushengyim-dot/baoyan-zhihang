import {test,after,beforeEach} from 'node:test';
import assert from 'node:assert/strict';
import React,{act} from 'react';
import TestRenderer from 'react-test-renderer';
import {TeacherDashboard} from '../src/TeacherDashboard.mjs';

globalThis.IS_REACT_ACT_ENVIRONMENT=true;
const tick=()=>new Promise(resolve=>setTimeout(resolve,0));
const response=(data,status=200)=>({status,ok:status>=200&&status<300,json:async()=>({data,message:data?.message||''})});
const text=view=>JSON.stringify(view.toJSON());
const click=async(view,label)=>{
 const target=view.root.findAllByType('button').find(item=>JSON.stringify(item.children).includes(label));
 assert.ok(target,`button ${label} missing`);
 await act(async()=>target.props.onClick({preventDefault(){}}));
};

const documentFixture=(overrides={})=>({
 schema_version:2,title:'我的推免志愿',
 qualification:{eligible:true,confirmed:true},acknowledged:true,
 personal_info:{basic:{name:'演示学生',institution:'北京交通大学',major:'计算机科学与技术'},study_work:{school:'北京交通大学'},enrollment:{student_id:'20260001'},contact:{phone:'13800000000',email:'student@example.edu.cn'},household:{province:'北京市'}},
 fee:{amount:100,paid:true,paid_at:'2026-12-05T02:26:59Z'},
 choices:[
  {id:'c1',institution:'北京大学',college:'计算机学院',program:'计算机技术',study_mode:'全日制',research_direction:'不区分研究方向',status:'admission_accepted',submitted_at:'2026-12-05T02:14:00Z'},
  {id:'c2',institution:'上海交通大学',college:'人工智能学院',program:'人工智能',study_mode:'全日制',research_direction:'不区分研究方向',status:'closed',submitted_at:'2026-12-05T02:10:00Z'},
 ],
 interview_notices:[{id:'i1',choice_id:'c1',institution:'北京大学',college:'计算机学院',program:'计算机技术',status:'accepted',created_at:'2026-12-05T02:28:12Z'}],
 admission_notices:[{id:'a1',choice_id:'c1',institution:'北京大学',college:'计算机学院',program:'计算机技术',status:'pending',created_at:'2026-12-05T02:28:34Z'}],
 messages:[{id:'m1',text:'演练：北京大学 发来待录取通知',created_at:'2026-12-05T02:28:34Z'}],
 ...overrides,
});
const rowFixture=(overrides={})=>({
 student_id:'acct-student-1',username:'demo01',name:'演示学生',institution:'北京交通大学',major:'计算机科学与技术',
 version:4,updated_at:'2026-12-05T02:30:00Z',qualification_confirmed:true,profile_complete:true,fee_paid:true,
 active_choices:0,choice_limit:3,accepted_institution:'北京大学',pending_notices:1,stage:'admission_accepted',stage_label:'已接受待录取',
 ...overrides,
});
const overviewFixture=()=>({
 summary:{students:2,qualification_confirmed:1,profile_complete:1,fee_paid:1,active_choices:1,pending_notices:1,accepted_admissions:1,choice_limit:3,generated_at:'2026-12-05T02:30:00Z'},
 students:[rowFixture(),rowFixture({student_id:'acct-student-2',username:'demo03',name:'',institution:'',qualification_confirmed:false,profile_complete:false,fee_paid:false,pending_notices:0,accepted_institution:'',stage:'not_started',stage_label:'未开始'})],
});

function mockFetch({role='teacher',overview=overviewFixture(),detail=documentFixture(),overviewStatus=200}={}){
 return async(path,options={})=>{
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({id:'teacher-1',role,username:'demo02'});
  if(path==='/api/v1/teacher/volunteer-overview')return response(overview,overviewStatus);
  if(path==='/api/v1/teacher/volunteer-overview/acct-student-1')return response(rowFixture({document:detail}));
  throw new Error(`unexpected request ${options.method||'GET'} ${path}`);
 };
}
async function render(options){
 globalThis.fetch=mockFetch(options);
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(TeacherDashboard));await tick()});
 return view;
}

beforeEach(()=>{globalThis.window={location:{pathname:'/teacher-dashboard',search:''},history:{pushState(){}}};});

test('教师看到汇总计数与学生列表，且不出现任何凭据字段',async()=>{
 const view=await render();
 const body=text(view);
 assert.match(body,/学生总数/);
 assert.match(body,/占用志愿名额/);
 assert.match(body,/待确认通知/);
 assert.match(body,/demo01/);
 assert.match(body,/已接受待录取/);
 assert.match(body,/未开始/);
 assert.match(body,/0\/3/);
 assert.doesNotMatch(body,/password/i);
 assert.doesNotMatch(body,/idempotency/i);
 await act(async()=>view.unmount());
});

test('学生账号访问数据后台被拒绝且看不到其他学生数据',async()=>{
 const view=await render({role:'student'});
 const body=text(view);
 assert.match(body,/仅对教师开放/);
 assert.doesNotMatch(body,/demo01/);
 assert.doesNotMatch(body,/北京大学/);
 await act(async()=>view.unmount());
});

test('展开学生详情显示六步进度、当前与历史志愿、通知和消息，且没有写操作按钮',async()=>{
 const view=await render();
 await click(view,'查看演练详情');
 const body=text(view);
 assert.match(body,/当前志愿/);
 assert.match(body,/历史记录（不占用 3 个平行志愿名额）/);
 assert.match(body,/上海交通大学/);
 assert.match(body,/已确认/);
 assert.match(body,/待确认/);
 assert.match(body,/情境时间：2026\/9\/24 14:28:34/);
 assert.match(body,/教师端只读/);
 const buttons=view.root.findAllByType('button').map(item=>JSON.stringify(item.children)).join('|');
 for(const forbidden of ['模拟发复试通知','模拟发待录取通知','接受待录取','确认参加','填报 / 添加志愿','撤销','修改']){
  assert.ok(!buttons.includes(forbidden),`teacher detail rendered a write action: ${forbidden}`);
 }
 await act(async()=>view.unmount());
});

test('筛选框按账号或院校过滤学生行',async()=>{
 const view=await render();
 const input=view.root.findAllByType('input').find(item=>item.props.type==='search');
 await act(async()=>{input.props.onChange({target:{value:'demo03'}});await tick()});
 const body=text(view);
 assert.match(body,/显示 1 \/ 2 人/);
 assert.doesNotMatch(body,/demo01/);
 await act(async()=>view.unmount());
});

test('没有学生演练数据时给出空态而不是空白表格',async()=>{
 const view=await render({overview:{summary:{students:0,qualification_confirmed:0,profile_complete:0,fee_paid:0,active_choices:0,pending_notices:0,accepted_admissions:0,choice_limit:3,generated_at:'2026-12-05T02:30:00Z'},students:[]}});
 assert.match(text(view),/还没有学生开始推免演练/);
 await act(async()=>view.unmount());
});

after(()=>{delete globalThis.fetch;delete globalThis.window;delete globalThis.IS_REACT_ACT_ENVIRONMENT;});
