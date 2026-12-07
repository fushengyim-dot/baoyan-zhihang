import React,{useEffect,useRef,useState} from 'react';
import {TeacherNav} from './TeacherNav.mjs';
import {LoginRequired} from './TeacherLogin.mjs';
import {goHome} from './auth.mjs';
import {scenarioTime} from './scenarioTime.mjs';

const h=React.createElement;
async function read(path){
 const response=await fetch(path,{credentials:'same-origin'});
 const body=await response.json();
 if(!response.ok){const error=new Error(body.message||'请求失败');error.status=response.status;throw error;}
 return body.data;
}

const eventLabels={profile_saved:'学生保存了背景档案',positioning_generated:'学生生成了定位报告',volunteer_plan_saved:'学生保存了志愿方案',information_search_completed:'学生完成了一次信息检索'};
function eventDescription(event){
 if(event.event_type==='information_search_completed')return `完成一次信息检索（本页返回 ${event.result_count} 条）`;
 return `${eventLabels[event.event_type]||'学生操作'} · 第${event.version}版`;
}
const profileFields=[['本科院校','institution'],['年级','grade'],['专业','major'],['成绩 / 排名概况','summary']];

function PositioningDetails({profile,detail,onLoad,loading}){
 const background=profile.profile||{};
 return h('article',{className:'teacher-profile-card',key:profile.id},
  h('h3',null,`${background.institution||'未填写院校'} · ${background.major||'未填写专业'}`),
  h('p',{className:'meta'},`学生账号：${profile.student_id} · 档案第${profile.version}版 · ${profile.submitted_at||'提交时间未记录'}`),
  profile.report_id
   ?h('button',{type:'button',onClick:()=>void onLoad(profile),disabled:loading},loading?'正在读取定位依据…':'查看档案与定位依据')
   :h('p',{className:'meta'},'该档案还没有定位报告。'),
  detail?.error&&h('p',{role:'alert'},'定位依据读取失败，请重试。'),
  detail?.data&&h('div',{className:'teacher-positioning-detail'},
   h('h4',null,'学生提交的背景'),
   h('dl',null,...profileFields.map(([label,key])=>h(React.Fragment,{key},h('dt',null,label),h('dd',null,String(background[key]??'未填写'))))),
   background.experiences?.length?h(React.Fragment,null,h('h4',null,'相关经历'),h('ul',null,...background.experiences.map((item,index)=>h('li',{key:index},item)))):null,
   background.preferences?.length?h(React.Fragment,null,h('h4',null,'升学偏好'),h('ul',null,...background.preferences.map((item,index)=>h('li',{key:index},item)))):null,
   h('h4',null,'定位报告'),
   h('p',null,detail.data.report?.summary||'暂无报告摘要。'),
   detail.data.report?.status&&h('p',{className:'meta'},`系统记录状态：${detail.data.report.status}`),
   h('h4',null,`现有依据条目（${detail.data.evidence?.length||0}）`),
   detail.data.evidence?.length?h('ol',{className:'teacher-evidence-list'},...detail.data.evidence.map((item,index)=>h('li',{key:`${item.knowledge_id||'evidence'}-${index}`},
    h('strong',null,`${item.knowledge_id||'未标识条目'} · 版本 ${item.knowledge_version||'未记录'}`),
    item.locator&&h('p',{className:'meta'},`原文位置：${item.locator}`),
    h('p',null,item.excerpt||'未提供原文摘录。'))))
    :h('p',null,'当前报告没有附带可展示的依据条目。'),
   h('p',{className:'teacher-evidence-notice'},'当前展示的依据来自本地合成演示内容。条目数量不是内部去向数据库覆盖率，也不代表真实冲、稳、保判断。')));
}

export function TeacherVolunteerPlans(){
 const [state,setState]=useState('loading');
 const [items,setItems]=useState([]);
 const [events,setEvents]=useState([]);
 const [profiles,setProfiles]=useState([]);
 const [drill,setDrill]=useState([]);
 const [studentHistory,setStudentHistory]=useState({});
 const [profileDetails,setProfileDetails]=useState({});
 const [historyLoading,setHistoryLoading]=useState('');
 const [profileLoading,setProfileLoading]=useState('');
 const session=useRef(0);

 async function loadStudentHistory(studentID){
  const version=session.current;
  setHistoryLoading(studentID);
  try{const history=await read(`/api/v1/teacher/student-interactions/${encodeURIComponent(studentID)}`);if(version===session.current)setStudentHistory(previous=>({...previous,[studentID]:{items:history}}));}
  catch{if(version===session.current)setStudentHistory(previous=>({...previous,[studentID]:{error:true}}));}
  finally{if(version===session.current)setHistoryLoading('');}
 }
 async function loadPositioningDetails(profile){
  const version=session.current;
  setProfileLoading(profile.id);
  try{
   const data=await read(`/api/v1/teacher/location-reports/${encodeURIComponent(profile.report_id)}`);
   if(version===session.current)setProfileDetails(previous=>({...previous,[profile.id]:{data}}));
  }catch{if(version===session.current)setProfileDetails(previous=>({...previous,[profile.id]:{error:true}}));}
  finally{if(version===session.current)setProfileLoading('');}
 }

 useEffect(()=>{
  let mounted=true;
  const refresh=async()=>{
   const version=++session.current;
   setItems([]);setEvents([]);setProfiles([]);setStudentHistory({});setProfileDetails({});setHistoryLoading('');setProfileLoading('');setState('loading');
   try{
    const mode=await read('/api/v1/account-auth-mode');
    if(!mounted||version!==session.current)return;
    if(mode.mode==='account'){
     try{const actor=await read('/api/v1/accounts/me');if(!mounted||version!==session.current)return;if(actor.role!=='teacher'){setState('login');goHome(actor.role);return;}}
     catch(err){if(!mounted||version!==session.current)return;if(err.status===401){setState('login');return;}throw err;}
    }
    if(mode.mode!=='account'&&mode.mode!=='synthetic')throw new Error('invalid authentication mode');
    const [plans,history,submittedProfiles,overview]=await Promise.all([
     read('/api/v1/teacher/student-volunteer-plans'),
     read('/api/v1/teacher/student-interactions'),
     read('/api/v1/teacher/student-profiles'),
     read('/api/v1/teacher/volunteer-overview').catch(()=>({students:[]})),
    ]);
    const drill=Array.isArray(overview?.students)?overview.students:[];
    if(mounted&&version===session.current){setItems(plans);setEvents(history);setProfiles(submittedProfiles);setDrill(drill);setState(plans.length||history.length||submittedProfiles.length||drill.length?'ready':'empty');}
   }catch(err){if(mounted&&version===session.current)setState(err.status===403?'forbidden':'error');}
  };
  const onVisibility=()=>{if(globalThis.document?.visibilityState==='visible')void refresh();};
  const onPageShow=event=>{if(event.persisted)void refresh();};
  globalThis.document?.addEventListener('visibilitychange',onVisibility);
  globalThis.window?.addEventListener('pageshow',onPageShow);
  void refresh();
  return()=>{mounted=false;session.current++;globalThis.document?.removeEventListener('visibilitychange',onVisibility);globalThis.window?.removeEventListener('pageshow',onPageShow);};
 },[]);

 let body;
 if(state==='loading')body=h('p',{role:'status'},'正在读取学生方案、档案和操作记录…');
 else if(state==='login')body=h(LoginRequired,{note:'学生情况仅对教师账号开放。'});
 else if(state==='forbidden')body=h('p',{role:'alert'},'当前账号无权查看学生方案、档案和操作记录。');
 else if(state==='error')body=h('p',{role:'alert'},'学生方案、档案或操作记录读取失败，请稍后重试。');
 else body=h(React.Fragment,null,
  h('section',{className:'teacher-drill'},
   h('h2',null,'升学演练进度'),
   h('p',{className:'meta'},'按每位学生最新一版演练文档统计：资格、个人信息、占用志愿名额、待确认通知与当前阶段。只读，不代学生操作。'),
   drill.length
    ?h('div',{className:'table-scroll'},h('table',{className:'teacher-table'},
      h('thead',null,h('tr',null,...['学生账号','姓名','本科院校','资格','个人信息','占用名额','待确认通知','当前阶段','最近更新'].map(label=>h('th',{key:label},label)))),
      h('tbody',null,...drill.map(row=>h('tr',{key:row.student_id},
       h('td',null,row.username||'未设置'),
       h('td',null,row.name||'未填写'),
       h('td',null,row.institution||'未填写'),
       h('td',null,row.qualification_confirmed?'已确认':'未确认'),
       h('td',null,row.profile_complete?'齐全':'待补全'),
       h('td',null,`${row.active_choices}/${row.choice_limit}`),
       h('td',null,row.pending_notices?`${row.pending_notices} 条`:'无'),
       h('td',null,h('span',{className:`stage-pill stage-${row.stage}`},row.stage_label||row.stage)),
       h('td',null,row.updated_at?scenarioTime(row.updated_at):'时间未记录'))))))
    :h('p',null,'暂时没有学生建立演练档案。'),
   h('p',null,h('a',{href:'/teacher-dashboard'},'去数据后台查看单个学生的资格、志愿、通知与消息详情 →'))),
  h('section',{className:'teacher-positioning'},
   h('h2',null,'学生背景与定位依据'),
   h('p',{className:'meta'},'最近最多显示20份已提交档案。只有授权教师可以打开档案和定位报告。当前依据为本地合成演示内容，不代表真实去向数据或冲、稳、保结论。'),
   profiles.length?h('div',{className:'teacher-profile-list'},...profiles.map(profile=>h(PositioningDetails,{key:profile.id,profile,detail:profileDetails[profile.id],onLoad:loadPositioningDetails,loading:profileLoading===profile.id}))):h('p',null,'暂时没有已提交的学生档案。')),
  h('section',null,h('h2',null,'历史志愿方案（旧版接口）'),items.length?h('div',{className:'results'},...items.map(item=>h('article',{className:'result-row',key:item.student_id},
   h('h3',null,item.plan?.title||'未命名方案'),
   h('p',{className:'meta'},`学生账号：${item.student_id} · 方案版本：${item.version}`),
   h('button',{type:'button',onClick:()=>void loadStudentHistory(item.student_id),disabled:historyLoading===item.student_id},historyLoading===item.student_id?'正在读取…':'查看该生操作记录'),
   studentHistory[item.student_id]?.error&&h('p',{role:'alert'},'操作记录读取失败，请重试。'),
   studentHistory[item.student_id]?.items&&h('ol',{className:'student-history'},...studentHistory[item.student_id].items.map((event,index)=>h('li',{key:`${event.record_id||event.idempotency_key||'search'}-${event.event_type}-${index}`},`${eventDescription(event)} · ${event.created_at||'时间未记录'}`))),
   h('ol',null,...(item.plan?.choices||[]).map((choice,index)=>h('li',{key:index},`${choice.institution}${choice.college?` · ${choice.college}`:''} · ${choice.program}`)))))):h('p',null,'暂时没有已保存的学生方案。')),
  h('section',{className:'teacher-interactions'},h('h2',null,'最近的学生操作记录'),h('p',{className:'meta'},'最多显示最近100条；保存档案、生成定位和保存方案记录版本，登录学生直接检索记录时间与本页结果条数。不保存档案正文、检索词或筛选内容；账号删除时一并删除记录。'),events.length?h('ol',null,...events.map((event,index)=>h('li',{key:`${event.record_id||'search'}-${event.event_type}-${index}`},h('strong',null,eventDescription(event)),h('p',null,`学生账号：${event.student_id}`),h('time',null,String(event.created_at||'时间未记录'))))):h('p',null,'暂时没有学生操作记录。')));
 if(state==='empty')body=h(React.Fragment,null,h('section',{className:'teacher-drill'},h('h2',null,'升学演练进度'),h('p',null,'暂时没有学生建立演练档案。'),h('p',null,h('a',{href:'/teacher-dashboard'},'去数据后台查看详情 →'))),h('section',{className:'teacher-positioning'},h('h2',null,'学生背景与定位依据'),h('p',null,'暂时没有已提交的学生档案。')),h('section',null,h('h2',null,'最近保存的志愿方案'),h('p',null,'暂时没有已保存的学生方案。')),h('section',{className:'teacher-interactions'},h('h2',null,'最近的学生操作记录'),h('p',null,'暂时没有学生操作记录。')));
 return h('main',{className:'portal'},h('header',{className:'portal-header'},h('div',null,h('p',{className:'portal-kicker'},'教师工作区'),h('h1',null,'学生情况'),h('p',null,'查看学生提交的背景、定位依据、志愿方案和相关操作记录。')),h(TeacherNav,{active:'/teacher-students'})),body,h('p',{className:'data-note'},'操作记录不保存档案正文、检索词或筛选内容；真实去向数据库覆盖分析、来源核验和冲稳保校准仍待后续数据与规则接入。'));
}
