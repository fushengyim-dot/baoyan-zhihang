import {test,after,beforeEach} from 'node:test';
import assert from 'node:assert/strict';
import React,{act} from 'react';
import TestRenderer from 'react-test-renderer';
import {VolunteerSimulation} from '../src/VolunteerSimulation.mjs';

globalThis.IS_REACT_ACT_ENVIRONMENT=true;
const tick=()=>new Promise(resolve=>setTimeout(resolve,0));
const response=(data,status=200)=>({status,ok:status>=200&&status<300,json:async()=>({data,message:data?.message||''})});
const text=view=>JSON.stringify(view.toJSON());
const click=async(view,label)=>{
 const target=view.root.findAllByType('button').find(item=>JSON.stringify(item.children).includes(label));
 assert.ok(target,`button ${label} missing`);
 await act(async()=>target.props.onClick({preventDefault(){}}));
};
const completeInfo={basic:{name:'演示学生',institution:'北京交通大学',major:'计算机',grade:'4'},photo:{url:''},household:{province:'北京市',city:'北京市'},study_work:{school:'北京交通大学',major:'计算机',rank:'前10%'},enrollment:{student_id:'20260001',level:'本科',enrollment_year:2023},contact:{phone:'13800000000',email:'student@example.edu.cn'},military:{status:'未入伍'},other:{notes:''}};
const choice=(id,institution='北京大学',status='waiting_interview')=>({id,province:'北京市',institution,level:'硕士',college:'计算机学院',program:'计算机技术',study_mode:'全日制',research_direction:'不区分研究方向',advisor:'不区分导师',status,submitted_at:'2026-09-21T09:00:00Z',unlock_at:'2099-09-23T09:00:00Z'});
const documentFixture=()=>({schema_version:2,title:'我的推免志愿',qualification:{eligible:true,confirmed:false},acknowledged:false,personal_info:completeInfo,fee:{amount:100,paid:false,paid_at:''},choices:[],interview_notices:[],admission_notices:[],messages:[]});

function mockFetch(document,handler){
 return async(path,options={})=>{
  if(path==='/api/v1/account-auth-mode')return response({mode:'account'});
  if(path==='/api/v1/accounts/me')return response({id:'student-1',role:'student'});
  if(path==='/api/v1/student-volunteer-system/me'&&(!options.method||options.method==='GET'))return response(document);
  if(path==='/api/v1/student-profiles/me')return response(null,404);
  if(handler)return handler(path,options);
  throw new Error(`unexpected request ${options.method||'GET'} ${path}`);
 };
}
async function render(document=documentFixture(),handler){
 globalThis.fetch=mockFetch(document,handler);
 let view;
 await act(async()=>{view=TestRenderer.create(React.createElement(VolunteerSimulation));await tick()});
 return view;
}

beforeEach(()=>{
 globalThis.window={location:{search:'',pathname:'/simulation',href:'http://localhost/simulation'},history:{pushState(_a,_b,url){globalThis.window.location.search=url.includes('?')?url.slice(url.indexOf('?')):''}}};
});

test('八个流程栏目逐栏都有实际内容，切换写入地址栏',async()=>{
 const view=await render();
 const cases=[['确认推免资格','六步流程'],['报名注意事项','我已阅读'],['填写个人信息','基本信息'],['网上交费','演练费用'],['我的志愿','单位名称'],['我的复试通知','复试通知'],['我的待录取通知','待录取通知'],['我的消息','系统消息']];
 for(const [step,expected] of cases){
  await click(view,step);
  assert.match(text(view),new RegExp(expected),`${step} has no content`);
 }
 assert.equal(globalThis.window.location.search,'?step=messages');
 await act(async()=>view.unmount());
});

test('我的志愿使用官方七列表格并显示逐条锁定倒计时',async()=>{
 const doc=documentFixture();doc.choices=[choice('choice-a')];
 const view=await render(doc);
 await click(view,'我的志愿');
 const headers=view.root.findAllByType('th').map(item=>item.children.join(''));
 assert.deepEqual(headers,['单位名称','院系所','专业名称','学习方式','研究方向','状态','操作']);
 assert.match(text(view),/等待复试通知/);
 assert.match(text(view),/剩余/);
 await act(async()=>view.unmount());
});

test('缺少前置信息时接口 409 会指明缺项并跳回个人信息',async()=>{
 const doc=documentFixture();
 const view=await render(doc,async(path,options)=>{
  if(path==='/api/v1/student-volunteer-system/me'&&options.method==='POST')return response({reason:'prerequisites_incomplete',message:'请先确认资格、阅读注意事项、补全个人信息并完成演练交费'},409);
  throw new Error('unexpected');
 });
 await click(view,'我的志愿');
 await click(view,'填报 / 添加志愿');
 await act(async()=>{
  const form=view.root.findAllByType('form').find(item=>item.props.className==='choice-editor');
  form.props.onSubmit({preventDefault(){}});
  await tick();
 });
 assert.match(text(view),/请先确认资格/);
 assert.equal(globalThis.window.location.search,'?step=personal');
 await act(async()=>view.unmount());
});

test('第四个平行志愿由状态数据阻止并提示上限',async()=>{
 const doc=documentFixture();doc.choices=[choice('a','北京大学'),choice('b','上海交通大学'),choice('c','北京交通大学'),{...choice('old','北京交通大学'),status:'institution_rejected'}];
 const view=await render(doc);
 await click(view,'我的志愿');
 assert.match(text(view),/最多填报 3 个平行志愿/);
 assert.match(text(view),/历史记录（不占用 3 个平行志愿名额）/);
 assert.equal(view.root.findAllByType('table').length,2);
 const add=view.root.findAllByType('button').find(item=>JSON.stringify(item.children).includes('填报 / 添加志愿'));
 assert.equal(add.props.disabled,true);
 await act(async()=>view.unmount());
});

test('接受待录取后资格页六步流程均已完成',async()=>{
 const doc=documentFixture();doc.qualification.confirmed=true;doc.acknowledged=true;doc.fee.paid=true;doc.choices=[choice('accepted','北京大学','admission_accepted')];doc.interview_notices=[{id:'i1',choice_id:'accepted',status:'accepted'}];doc.admission_notices=[{id:'a1',choice_id:'accepted',status:'accepted'}];
 const view=await render(doc);
 const timeline=view.root.findAllByType('ol').find(item=>item.props.className==='flow-timeline');
 assert.deepEqual(timeline.findAllByType('small').map(item=>item.children.join('')),Array(6).fill('已完成'));
 await act(async()=>view.unmount());
});

test('全页面使用推免情境时间，并区分即时演练与正式通知节奏',async()=>{
 const doc=documentFixture();
 doc.fee={amount:100,paid:true,paid_at:'2026-12-05T02:26:59Z'};
 doc.choices=[{...choice('accepted','北京大学','admission_accepted'),submitted_at:'2026-12-05T02:14:00Z',unlock_at:''},{...choice('legacy','上海交通大学','closed'),submitted_at:'',unlock_at:''}];
 doc.interview_notices=[{id:'i1',choice_id:'accepted',institution:'北京大学',college:'计算机学院',program:'计算机技术',status:'accepted',created_at:'2026-12-05T02:28:12Z'}];
 doc.admission_notices=[{id:'a1',choice_id:'accepted',institution:'北京大学',college:'计算机学院',program:'计算机技术',status:'accepted',created_at:'2026-12-05T02:28:34Z'}];
 doc.messages=[{id:'m1',text:'演练：北京大学已发出待录取通知',created_at:'2026-12-05T02:28:34Z'}];
 const view=await render(doc);
 assert.match(text(view),/2027年推免演练/);
 assert.match(text(view),/2026\/9\/24 · 待录取确认阶段/);
 await click(view,'我的志愿');
 assert.match(text(view),/旧档案补录/);
 assert.doesNotMatch(text(view),/暂无情境时间/);
 await click(view,'网上交费');
 assert.match(text(view),/情境支付时间/);
 assert.match(text(view),/2026\/9\/21/);
 assert.doesNotMatch(text(view),/2026\/12\/5/);
 await click(view,'我的复试通知');
 assert.match(text(view),/情境发送时间：2026\/9\/22/);
 assert.match(text(view),/2026年9月22日8:00/);
 assert.match(text(view),/并非提交志愿后必然秒到/);
 await click(view,'我的待录取通知');
 assert.match(text(view),/情境发送时间：2026\/9\/24 14:28:34/);
 assert.match(text(view),/2026年9月24日14:00/);
 await click(view,'我的消息');
 assert.match(text(view),/情境时间：2026\/9\/24 14:28:34/);
 await act(async()=>view.unmount());
});

test('模拟发复试通知后立即跳转通知页展示',async()=>{
 const doc=documentFixture();doc.choices=[choice('choice-a')];
 const updated={...doc,choices:[{...doc.choices[0],status:'interview_sent'}],interview_notices:[{id:'i1',choice_id:'choice-a',institution:'北京大学',college:'计算机学院',program:'计算机技术',status:'pending',created_at:'2026-12-05T02:28:12Z'}]};
 const view=await render(doc,async(path,options)=>{
  if(path==='/api/v1/student-volunteer-system/me'&&options.method==='POST')return response(updated);
  throw new Error('unexpected');
 });
 await click(view,'我的志愿');
 await click(view,'模拟发复试通知');
 assert.equal(globalThis.window.location.search,'?step=interviews');
 assert.match(text(view),/情境发送时间：2026\/9\/22/);
 assert.match(text(view),/确认参加/);
 await act(async()=>view.unmount());
});

after(()=>{delete globalThis.fetch;delete globalThis.window;delete globalThis.IS_REACT_ACT_ENVIRONMENT;});
