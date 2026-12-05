import React,{useEffect,useRef,useState} from 'react';
import {TeacherNav} from './TeacherNav.mjs';
import {LoginRequired,TeacherAccount} from './TeacherLogin.mjs';
import {goHome} from './auth.mjs';
import {scenarioTime,messageScenarioKind} from './scenarioTime.mjs';
import {choiceStatusLabels,noticeStatusLabels,choiceIsActive,stageLabels} from './simulationLabels.mjs';

const h=React.createElement;

async function read(path){
 const response=await fetch(path,{credentials:'same-origin'});
 const body=await response.json();
 if(!response.ok){const error=new Error(body.message||'请求失败');error.status=response.status;throw error;}
 return body.data;
}

const summaryCards=[
 ['students','学生总数','已建立演练档案的学生'],
 ['qualification_confirmed','已确认推免资格','完成第 1 步'],
 ['profile_complete','个人信息齐全','八项必填已填'],
 ['active_choices','占用志愿名额','上限每人 3 条'],
 ['pending_notices','待确认通知','复试与待录取合计'],
 ['accepted_admissions','已接受待录取','流程完成'],
];

function timelineFor(doc){
 const accepted=doc.choices.some(choice=>choice.status==='admission_accepted');
 return [
  ['确认推免资格',doc.qualification.confirmed],
  ['填报个人信息',!!doc.personal_info?.basic?.name],
  ['填报志愿',doc.choices.length>0],
  ['确认复试通知',doc.interview_notices.some(item=>item.status==='accepted')],
  ['参加复试',doc.interview_notices.some(item=>item.status==='accepted')||doc.choices.some(choice=>choice.status==='interview_confirmed')],
  ['确认待录取结果',accepted],
 ];
}

function choiceTable(items,emptyText){
 if(!items.length)return h('p',{className:'empty-state'},emptyText);
 return h('div',{className:'table-scroll'},h('table',{className:'volunteer-table teacher-readonly'},
  h('thead',null,h('tr',null,...['单位名称','院系所','专业名称','学习方式','研究方向','状态'].map(label=>h('th',{key:label},label)))),
  h('tbody',null,...items.map(choice=>h('tr',{key:choice.id},
   h('td',null,choice.institution),h('td',null,choice.college),h('td',null,choice.program),
   h('td',null,choice.study_mode),h('td',null,choice.research_direction),
   h('td',null,choiceStatusLabels[choice.status]||choice.status,
    choice.submitted_at&&h('small',{className:'choice-time'},`情境提交：${scenarioTime(choice.submitted_at)}`)))))));
}

function noticeList(items,kind,emptyText){
 if(!items.length)return h('p',{className:'empty-state'},emptyText);
 return h('div',{className:'mock-notice-list'},...items.map(item=>h('article',{className:'mock-notice',key:item.id},
  h('div',null,h('strong',null,item.institution),h('p',null,`${item.college} · ${item.program}`),h('p',{className:'meta'},`情境发送时间：${scenarioTime(item.created_at,kind)}`)),
  h('div',{className:'mock-notice-actions'},h('span',{className:'status-pill'},noticeStatusLabels[item.status]||item.status)))));
}

function Detail({row}){
 const doc=row.document;
 if(!doc)return h('p',{role:'alert'},'该学生的演练文档为空。');
 const current=doc.choices.filter(choice=>choiceIsActive(choice)||choice.status==='admission_accepted');
 const history=doc.choices.filter(choice=>!choiceIsActive(choice)&&choice.status!=='admission_accepted');
 const recent=[...doc.messages].slice(-5).reverse();
 return h('section',{className:'teacher-detail','aria-label':`${row.username} 的推免演练详情`},
  h('div',{className:'teacher-detail-heading'},h('h3',null,`${doc.personal_info?.basic?.name||'未填写姓名'} · ${row.username}`),
   h('p',{className:'meta'},`${doc.personal_info?.basic?.institution||'院校未填'} ${doc.personal_info?.basic?.major||''} · 档案第 ${row.version} 版 · 最近更新 ${scenarioTime(row.updated_at)} · 只读`)),
  h('ol',{className:'flow-timeline teacher-flow'},...timelineFor(doc).map(([label,done],index)=>h('li',{className:done?'done':'',key:label},h('span',null,index+1),h('strong',null,label),h('small',null,done?'已完成':'待办理')))),
  h('section',{className:'choice-group'},h('div',{className:'choice-group-heading'},h('h3',null,'当前志愿'),h('p',null,`占用名额 ${row.active_choices}/${row.choice_limit}${row.accepted_institution?` · 已接受 ${row.accepted_institution} 待录取`:''}`)),choiceTable(current,'当前没有占用名额的志愿。')),
  history.length>0&&h('section',{className:'choice-group history-group'},h('h3',null,'历史记录（不占用 3 个平行志愿名额）'),h('p',{className:'field-note'},'已拒绝、已撤销或已结束的记录只用于回看。'),choiceTable(history,'')),
  h('div',{className:'teacher-detail-columns'},
   h('section',null,h('h3',null,'我的复试通知'),noticeList(doc.interview_notices,'interview','暂无复试通知。')),
   h('section',null,h('h3',null,'我的待录取通知'),noticeList(doc.admission_notices,'admission','暂无待录取通知。'))),
  h('section',null,h('h3',null,'最近消息'),recent.length?h('div',{className:'mock-messages'},...recent.map(item=>h('article',{key:item.id},h('p',null,item.text),h('time',null,`情境时间：${scenarioTime(item.created_at,messageScenarioKind(item.text))}`)))):h('p',{className:'empty-state'},'暂无系统消息。')),
  h('p',{className:'data-note'},'教师端只读：不能代学生确认资格、填报志愿或处理通知；演练日期为虚拟情境时间。'));
}

export function TeacherDashboard(){
 const [state,setState]=useState('loading');
 const [overview,setOverview]=useState(null);
 const [filter,setFilter]=useState('');
 const [detail,setDetail]=useState({id:'',data:null,error:''});
 const [detailLoading,setDetailLoading]=useState('');
 const [who,setWho]=useState(null);
 const session=useRef(0);

 async function refresh(){
  const version=++session.current;setState('loading');setDetail({id:'',data:null,error:''});setWho(null);
  try{
   const mode=await read('/api/v1/account-auth-mode');
   if(mode.mode==='account'){
    try{const actor=await read('/api/v1/accounts/me');if(version!==session.current)return;if(actor.role!=='teacher'){setWho(null);setState('login');goHome(actor.role);return;}setWho(actor);}
    catch(err){if(version!==session.current)return;if(err.status===401){setState('login');return;}throw err;}
   }
   const data=await read('/api/v1/teacher/volunteer-overview');
   if(version===session.current){setOverview(data);setState(data.students.length?'ready':'empty');}
  }catch(err){if(version===session.current)setState(err.status===403?'forbidden':'error');}
 }

 async function openDetail(studentID){
  if(detail.id===studentID){setDetail({id:'',data:null,error:''});return;}
  const version=session.current;setDetailLoading(studentID);
  try{const row=await read(`/api/v1/teacher/volunteer-overview/${encodeURIComponent(studentID)}`);if(version===session.current)setDetail({id:studentID,data:row,error:''});}
  catch{if(version===session.current)setDetail({id:studentID,data:null,error:'详情读取失败，请重试。'});}
  finally{if(version===session.current)setDetailLoading('');}
 }

 useEffect(()=>{
  void refresh();
  const onVisibility=()=>{if(globalThis.document?.visibilityState==='visible')void refresh();};
  const onPageShow=event=>{if(event.persisted)void refresh();};
  globalThis.document?.addEventListener?.('visibilitychange',onVisibility);globalThis.window?.addEventListener?.('pageshow',onPageShow);
  return()=>{session.current++;globalThis.document?.removeEventListener?.('visibilitychange',onVisibility);globalThis.window?.removeEventListener?.('pageshow',onPageShow);};
 },[]);

 const rows=overview?.students||[];
 const keyword=filter.trim().toLowerCase();
 const visible=keyword?rows.filter(row=>[row.username,row.name,row.institution,row.major].filter(Boolean).some(value=>String(value).toLowerCase().includes(keyword))):rows;

 const header=h('header',{className:'portal-header'},h('div',null,h('p',{className:'portal-kicker'},'教师工作区'),h('h1',null,'推免演练数据后台'),h('p',null,'汇总学生演练进度，查看单个学生的资格、志愿、通知与消息。只读，不代学生操作。'),who&&h(TeacherAccount,{username:who.username,role:who.role,onSignedOut:refresh})),h(TeacherNav,{active:'/teacher-dashboard'}));

 let body;
 if(state==='loading')body=h('p',{role:'status'},'正在读取学生演练数据…');
 else if(state==='login')body=h(LoginRequired,{note:'数据后台仅对教师账号开放；登录后自动加载学生演练汇总。'});
 else if(state==='forbidden')body=h('p',{role:'alert'},'该数据后台仅对教师开放，学生账号无法查看其他学生的演练数据。');
 else if(state==='error')body=h('p',{role:'alert'},'学生演练数据读取失败，请稍后重试。');
 else if(state==='empty')body=h('p',{className:'empty-state'},'还没有学生开始推免演练。学生完成资格确认后，这里会出现汇总。');
 else body=h(React.Fragment,null,
  h('section',{className:'teacher-metrics','aria-label':'演练汇总'},...summaryCards.map(([key,label,hint])=>h('article',{key},h('span',null,label),h('strong',null,String(overview.summary[key]??0)),h('small',null,hint)))),
  h('p',{className:'data-note'},`演练情境时间：${scenarioTime(overview.summary.generated_at)} · 统计口径为每位学生最新一版演练文档，最多 50 人。`),
  h('div',{className:'teacher-filter'},h('label',null,'按账号、姓名或院校筛选',h('input',{type:'search',value:filter,maxLength:60,onChange:event=>setFilter(event.target.value)})),h('p',{className:'meta'},`显示 ${visible.length} / ${rows.length} 人`)),
  h('div',{className:'table-scroll'},h('table',{className:'teacher-table'},
   h('thead',null,h('tr',null,...['学生账号','姓名','本科院校','资格','个人信息','占用名额','待确认通知','当前状态','最近更新','操作'].map(label=>h('th',{key:label},label)))),
   h('tbody',null,...visible.map(row=>h('tr',{key:row.student_id,className:detail.id===row.student_id?'selected':''},
    h('td',null,row.username||row.student_id),h('td',null,row.name||'未填写'),h('td',null,row.institution||'未填写'),
    h('td',null,row.qualification_confirmed?'已确认':'未确认'),h('td',null,row.profile_complete?'齐全':'待补全'),
    h('td',null,`${row.active_choices}/${row.choice_limit}`),h('td',null,row.pending_notices?`${row.pending_notices} 条`:'无'),
    h('td',null,h('span',{className:`stage-pill stage-${row.stage}`},stageLabels[row.stage]||row.stage)),
    h('td',null,scenarioTime(row.updated_at)),
    h('td',null,h('button',{type:'button',className:'text-button',disabled:detailLoading===row.student_id,onClick:()=>void openDetail(row.student_id)},detailLoading===row.student_id?'读取中…':detail.id===row.student_id?'收起详情':'查看演练详情'))))))),
  detail.error&&h('p',{role:'alert'},detail.error),
  detail.data&&h(Detail,{row:detail.data}),
  h('p',{className:'data-note'},'只展示演练业务状态；不展示密码、会话或档案正文以外的检索内容。所有招生单位动作均为学生端演练模拟。'));

 return h('main',{className:'portal teacher-dashboard'},header,body);
}
