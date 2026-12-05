import {newIdempotencyKey} from './idempotency.mjs';
import React,{useEffect,useRef,useState} from 'react';
import {StudentNav} from './StudentNav.mjs';
import {StudentPrivacyNotice} from './StudentPrivacyNotice.mjs';
import {DemoAccountHints} from './DemoAccountHints.mjs';
const h=React.createElement;
const identities=[['n3-student-1','合成学生甲'],['n3-student-2','合成学生乙'],['n3-teacher-1','合成教师']];
const emptyProfile=()=>({institution:'',grade:'',major:'',summary:'',experiences:[],preferences:[],honors:[],plan:''});
const syntheticProfile=()=>({institution:'示例本科院校甲',grade:3,major:'计算机',summary:'合成成绩区间A',experiences:['合成课程项目'],preferences:['计算与智能方向'],honors:['合成竞赛奖项'],plan:'9 月前完成材料梳理与联系准备。'});
async function api(path,method='GET',data,headers={}){const r=await fetch(path,{method,credentials:'same-origin',headers:{...(data?{'Content-Type':'application/json'}:{}),...headers},body:data?JSON.stringify(data):undefined});const b=await r.json();if(!r.ok){const error=new Error(b.message||'请求失败');error.status=r.status;throw error}return b.data}
function profileInputError(profile){
 const length=value=>Array.from(String(value??'')).length;
 if(length(profile.institution.trim())<1||length(profile.institution)>120)return '本科院校需填写1–120个字符。';
 if(!Number.isInteger(profile.grade)||profile.grade<1||profile.grade>8)return '年级需填写1–8的整数。';
 if(length(profile.major.trim())<1||length(profile.major)>120)return '专业需填写1–120个字符。';
 if(length(profile.summary.trim())<1||length(profile.summary)>300)return '成绩 / 排名概况需填写1–300个字符。';
 if(profile.experiences.length>8)return '经历最多填写8条，请调整后再提交。';
 if(profile.experiences.some(item=>length(item.trim())<1||length(item)>300))return '每条经历需填写1–300个字符；空行可以留空。';
 if(profile.preferences.length>8)return '升学偏好最多填写8条，请调整后再提交。';
 if(profile.preferences.some(item=>length(item.trim())<1||length(item)>120))return '每条升学偏好需填写1–120个字符；空行可以留空。';
 if(profile.honors.length>8)return '竞赛与荣誉最多填写8条，请调整后再提交。';
 if(profile.honors.some(item=>length(item.trim())<1||length(item)>300))return '每条竞赛与荣誉需填写1–300个字符；空行可以留空。';
 if(length(profile.plan.trim())>300)return '时间规划需填写300字以内。';
 return '';
}
const profileSegments=[
 {title:'基本信息',required:'basic'},
 {title:'学业成绩',required:'grade'},
 {title:'科研经历',optional:'research'},
 {title:'竞赛与荣誉',optional:'honors'},
 {title:'目标院校',optional:'preference'},
 {title:'时间规划',optional:'plan'}
];

function ProfileForm({profile,setProfile,onSubmit,onRestore,restoreBusy,retryPending}){
 const [active,setActive]=useState(0);
 const [done,setDone]=useState(()=>profileSegments.map(()=>false));
 const [segmentNotice,setSegmentNotice]=useState('');
 const length=value=>Array.from(String(value??'')).length;
 const markDone=index=>setDone(previous=>previous.map((flag,i)=>i===index?true:flag));
 function saveSegment(index){
  setSegmentNotice('');
  if(index===0&&(length(profile.institution.trim())<1||length(profile.major.trim())<1)){setSegmentNotice('请先填写本科院校和专业。');return;}
  if(index===1&&(!Number.isInteger(profile.grade)||profile.grade<1||profile.grade>8||length(profile.summary.trim())<1)){setSegmentNotice('请先填写年级（1–8）和成绩 / 排名概况。');return;}
  markDone(index);
  setActive(previous=>Math.min(previous+1,profileSegments.length-1));
 }
 const textLines=value=>value.split(/\r?\n/).filter(item=>item.trim());
 const section=(index,title,...controls)=>(
  h('fieldset',{key:title,className:index===active?'segment-active':'segment-hidden'},
   h('legend',null,`${index+1}. ${title}${done[index]?' · 已完成':''}`),
   controls,
   index<profileSegments.length-1&&h('button',{type:'button',onClick:()=>saveSegment(index)},'保存本段'),
   index>0&&h('button',{type:'button',className:'text-button',onClick:()=>setActive(previous=>Math.max(previous-1,0))},'← 上一步'))
 );
 return h('form',{onSubmit:e=>void onSubmit(e)},
  h('h2',null,'手动填写背景'),
  h('button',{type:'button',onClick:onRestore,disabled:restoreBusy},restoreBusy?'正在读取已保存内容…':'读取已保存档案和最近定位结果'),
  h('nav',{className:'segment-nav','aria-label':'问卷分段'},...profileSegments.map((seg,index)=>h('button',{type:'button',key:seg.title,onClick:()=>setActive(index)},`${index+1}. ${seg.title}${done[index]?' · 已完成':''}`))),
  segmentNotice&&h('p',{role:'alert'},segmentNotice),
  section(0,'基本信息',
   h('label',null,'本科院校',h('input',{type:'text',value:profile.institution,maxLength:120,onChange:e=>setProfile(prev=>({...prev,institution:e.target.value})),required:true})),
   h('label',null,'专业',h('input',{type:'text',value:profile.major,maxLength:120,onChange:e=>setProfile(prev=>({...prev,major:e.target.value})),required:true}))),
  section(1,'学业成绩',
   h('label',null,'年级',h('input',{type:'number',value:profile.grade,min:1,max:8,onChange:e=>setProfile(prev=>({...prev,grade:Number(e.target.value)})),required:true})),
   h('label',null,'成绩 / 排名概况',h('input',{type:'text',value:profile.summary,maxLength:300,onChange:e=>setProfile(prev=>({...prev,summary:e.target.value})),required:true}))),
  section(2,'科研经历',
   h('label',null,'经历（可选，每行一条，最多8条）',h('textarea',{value:(profile.experiences||[]).join('\n'),rows:4,onChange:e=>setProfile(prev=>({...prev,experiences:textLines(e.target.value)}))}))),
  section(3,'竞赛与荣誉',
   h('label',null,'竞赛与荣誉（可选，每行一条，最多8条）',h('textarea',{value:(profile.honors||[]).join('\n'),rows:4,onChange:e=>setProfile(prev=>({...prev,honors:textLines(e.target.value)}))}))),
  section(4,'目标院校',
   h('label',null,'升学偏好（可选，每行一条，最多8条）',h('textarea',{value:(profile.preferences||[]).join('\n'),rows:4,onChange:e=>setProfile(prev=>({...prev,preferences:textLines(e.target.value)}))}))),
  section(5,'时间规划',
   h('label',null,'时间规划（可选，300字以内）',h('textarea',{value:profile.plan,rows:3,maxLength:300,onChange:e=>setProfile(prev=>({...prev,plan:e.target.value}))}))),
  h('button',{type:'submit',disabled:retryPending},retryPending?'档案已保存，请先重试定位报告':'提交档案并生成定位报告'));
}

export function N3Demo(){
 const [identity,setIdentity]=useState('');const [profile,setProfile]=useState(emptyProfile);const [result,setResult]=useState('');const [records,setRecords]=useState([]);const [error,setError]=useState('');
 const [restoreBusy,setRestoreBusy]=useState(false);const [reportBusy,setReportBusy]=useState(false);const [retryableReport,setRetryableReport]=useState(false);const pendingReport=useRef({key:'',id:''});
 const sessionVersion=useRef(0);const [authMode,setAuthMode]=useState('loading');const [account,setAccount]=useState(null);const [username,setUsername]=useState('');const [password,setPassword]=useState('');const [newPassword,setNewPassword]=useState('');const [deletePassword,setDeletePassword]=useState('');const [notice,setNotice]=useState('');
 function clearPrivateWorkspace(nextProfile=emptyProfile()){setProfile(nextProfile);setResult('');setRecords([]);setError('');setNotice('');setRetryableReport(false);setReportBusy(false);setRestoreBusy(false);pendingReport.current={key:'',id:''};}
 useEffect(()=>{let active=true;(async()=>{try{const mode=await api('/api/v1/account-auth-mode');if(!active)return;if(mode.mode!=='account'&&mode.mode!=='synthetic')throw new Error('invalid mode');if(mode.mode==='account'){try{const current=await api('/api/v1/accounts/me');if(active){setAccount(current);setIdentity(current.role==='teacher'?'n3-teacher-1':current.id);setAuthMode('account')}}catch(err){if(active){setAccount(null);setIdentity('');setAuthMode(err.status===401?'account':'unavailable')}}}else if(active)setAuthMode(mode.mode)}catch{if(active)setAuthMode('unavailable')}})();return()=>{active=false}},[]);
 async function accountSubmit(e,register=false){e.preventDefault();const version=sessionVersion.current;try{const data=await api(register?'/api/v1/accounts':'/api/v1/sessions','POST',{username,password});if(version!==sessionVersion.current)return;setPassword('');setError('');if(register){setNotice(data.message)}else{sessionVersion.current++;clearPrivateWorkspace();setAccount(data);setIdentity(data.role==='teacher'?'n3-teacher-1':data.id);setNotice('登录成功')}}catch(err){if(version!==sessionVersion.current)return;setPassword('');setNotice('');setError(err.status===401?'登录失败，请检查账号或密码。':err.status===400?'输入不符合要求，请检查用户名和密码。':'服务暂不可用，请稍后重试。')}}
 async function logout(){try{await api('/api/v1/sessions/current','DELETE');sessionVersion.current++;clearPrivateWorkspace();setAccount(null);setIdentity('');setPassword('');setNewPassword('');setDeletePassword('');setNotice('已退出登录')}catch{setError('退出失败，请重试。')}}
 async function changePassword(e){e.preventDefault();try{await api('/api/v1/accounts/me/password','PUT',{current_password:password,new_password:newPassword});sessionVersion.current++;clearPrivateWorkspace();setPassword('');setNewPassword('');setAccount(null);setIdentity('');setDeletePassword('');setNotice('密码已修改，请重新登录。')}catch{setPassword('');setNewPassword('');setError('修改密码失败，请检查输入。')}}
 async function deleteAccount(e){e.preventDefault();if(!window.confirm('删除账号及关联的档案、定位报告、志愿方案和操作记录？此操作无法撤销。'))return;try{await api('/api/v1/accounts/me','DELETE',{password:deletePassword});sessionVersion.current++;clearPrivateWorkspace();setDeletePassword('');setPassword('');setNewPassword('');setAccount(null);setIdentity('');setNotice('账号已删除。')}catch{setDeletePassword('');setError('删除失败，请检查密码或稍后重试。')}}
 async function login(id){const version=++sessionVersion.current;clearPrivateWorkspace();setIdentity('');try{await api('/api/v1/synthetic-sessions','POST',{identity:id});if(version!==sessionVersion.current)return;clearPrivateWorkspace(id==='n3-teacher-1'?emptyProfile():syntheticProfile());setIdentity(id);}catch{if(version===sessionVersion.current)setError('本地合成演示暂不可用，请确认本地服务已启用。');}}
 function updateProfile(next){setProfile(next);setRetryableReport(false);setError('');setNotice('')}
 async function generateReport(version=sessionVersion.current){if(version!==sessionVersion.current)return;setReportBusy(true);setError('');try{if(!pendingReport.current.key)pendingReport.current.key=newIdempotencyKey();if(!pendingReport.current.id){const created=await api('/api/v1/location-reports','POST',{}, {'Idempotency-Key':pendingReport.current.key});if(version!==sessionVersion.current)return;pendingReport.current.id=created.id;}const report=await api('/api/v1/location-reports/'+pendingReport.current.id);if(version!==sessionVersion.current)return;setResult(report.summary);setRetryableReport(false);setNotice('档案已保存并生成定位报告。');setError('');pendingReport.current={key:'',id:''};}catch{if(version!==sessionVersion.current)return;setRetryableReport(true);setError('档案已保存，但定位报告生成或读取失败。可单独重试，不会重复提交档案。');}finally{if(version===sessionVersion.current)setReportBusy(false)}}
 async function submit(e){e.preventDefault();const version=sessionVersion.current;const validation=profileInputError(profile);if(validation){setError(validation);return}try{await api('/api/v1/student-profiles','POST',profile,{'Idempotency-Key':newIdempotencyKey()});if(version!==sessionVersion.current)return;pendingReport.current={key:'',id:''};setRetryableReport(true);setNotice('档案已保存，正在生成定位报告…');await generateReport(version);}catch{if(version!==sessionVersion.current)return;setRetryableReport(false);setNotice('');setError('档案保存失败，请检查字段后重试。');}}
 async function restore(){const version=sessionVersion.current;setRestoreBusy(true);setError('');setNotice('');setRetryableReport(false);pendingReport.current={key:'',id:''};try{const saved=await api('/api/v1/student-profiles/me');if(version!==sessionVersion.current)return;updateProfile({institution:saved.institution||'',grade:saved.grade||1,major:saved.major||'',summary:saved.summary||'',experiences:Array.isArray(saved.experiences)?saved.experiences:[],preferences:Array.isArray(saved.preferences)?saved.preferences:[]});try{const report=await api('/api/v1/location-reports/me');if(version!==sessionVersion.current)return;setResult(report.summary||'');setNotice('已恢复最近保存的档案和定位结果。')}catch(err){if(version!==sessionVersion.current)return;setResult('');setNotice(err.status===404?'已恢复最近保存的档案；目前还没有定位报告。':'已恢复最近保存的档案；最近定位结果暂时读取失败。');}}catch(err){if(version!==sessionVersion.current)return;setResult('');setNotice(err.status===404?'还没有找到已保存的档案。':'已保存档案暂时读取失败，请稍后重试。');}finally{if(version===sessionVersion.current)setRestoreBusy(false)}}
 async function teacher(){const version=sessionVersion.current;try{const data=await api('/api/v1/teacher/student-profiles');if(version!==sessionVersion.current)return;setRecords(data);setResult('');setError('');}catch{if(version===sessionVersion.current)setError('教师只读数据暂不可用。');}}
 async function readEvidence(id){const version=sessionVersion.current;try{const data=await api('/api/v1/teacher/location-reports/'+id);if(version!==sessionVersion.current)return;setResult(JSON.stringify(data));setError('');}catch{if(version===sessionVersion.current)setError('内部依据暂不可用。');}}
 return h('main',null,h('header',null,h('h1',null,'背景定位演示'),h('p',{className:'muted'},authMode==='account'?'本地账号模式；档案和定位报告可由授权教师查看，当前内容仅供演示。':'仅本地合成身份与虚构数据，档案和定位报告可由教师查看。')),h(StudentNav,{active:'positioning'}),h(StudentPrivacyNotice),h('section',null,authMode==='loading'&&h('p',null,'正在检查登录方式…'),authMode==='unavailable'&&h('p',{role:'alert'},'登录服务暂不可用，请刷新重试。'),authMode==='synthetic'&&h(React.Fragment,null,h('h2',null,'选择合成身份'),...identities.map(([id,label])=>h('button',{key:id,className:'n3-identity',onClick:()=>void login(id)},label))),authMode==='account'&&!account&&h('form',{onSubmit:e=>void accountSubmit(e)},h('h2',null,'账号登录'),h(DemoAccountHints),h('label',null,'用户名',h('input',{value:username,onChange:e=>setUsername(e.target.value),autoComplete:'username',required:true})),h('label',null,'密码',h('input',{type:'password',value:password,onChange:e=>setPassword(e.target.value),autoComplete:'current-password',required:true})),h('button',{type:'submit'},'登录'),h('button',{type:'button',onClick:e=>void accountSubmit(e,true)},'注册学生账号')),authMode==='account'&&account&&h(React.Fragment,null,h('p',null,'当前账号：'+account.username+'（'+(account.role==='teacher'?'教师':'学生')+'）'),h('button',{type:'button',onClick:()=>void logout()},'退出登录'),h('form',{onSubmit:e=>void changePassword(e)},h('label',null,'当前密码',h('input',{type:'password',value:password,onChange:e=>setPassword(e.target.value),autoComplete:'current-password',required:true})),h('label',null,'新密码',h('input',{type:'password',value:newPassword,onChange:e=>setNewPassword(e.target.value),autoComplete:'new-password',required:true})),h('button',{type:'submit'},'修改密码')),h('form',{onSubmit:e=>void deleteAccount(e)},h('label',null,'删除账号密码',h('input',{type:'password',value:deletePassword,onChange:e=>setDeletePassword(e.target.value),autoComplete:'current-password',required:true})),h('button',{type:'submit'},'删除账号'))),notice&&h('p',{role:'status'},notice),authMode==='synthetic'&&identity&&h('p',null,'当前身份：'+(identities.find(x=>x[0]===identity)?.[1]||'')),identity==='n3-teacher-1'?h(React.Fragment,null,h('button',{onClick:()=>void teacher()},'查看已提交合成档案'),...records.map((r)=>h('article',{key:r.id},h('p',null,'合成学生：'+r.student_id+' · 档案版本：'+r.version),r.report_id&&h('button',{onClick:()=>void readEvidence(r.report_id)},'查看内部依据')))):identity?h(ProfileForm,{profile,setProfile:updateProfile,onSubmit:submit,onRestore:restore,restoreBusy,retryPending:retryableReport}):null,retryableReport&&identity&&h('button',{type:'button',onClick:()=>void generateReport(),disabled:reportBusy},reportBusy?'正在重试定位报告…':'重试定位报告'),result&&h('pre',{'aria-live':'polite'},result),error&&h('p',{role:'alert'},error)));
}
