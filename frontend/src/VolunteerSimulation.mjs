import React,{useEffect,useRef,useState} from 'react';
import {StudentNav} from './StudentNav.mjs';
import {StudentPrivacyNotice} from './StudentPrivacyNotice.mjs';

const h=React.createElement;

async function api(path,method='GET',data,headers={}){
 const response=await fetch(path,{method,credentials:'same-origin',headers:{...(data?{'Content-Type':'application/json'}:{}),...headers},body:data?JSON.stringify(data):undefined});
 const body=await response.json();
 if(!response.ok){const error=new Error(body.message||'请求失败');error.status=response.status;error.data=body.data||null;throw error;}
 return body.data;
}

export function VolunteerSimulation(){
 const [state,setState]=useState('loading');
 const [role,setRole]=useState('');
 const [plan,setPlan]=useState({title:'我的推免志愿',choices:[]});
 const [draft,setDraft]=useState({institution:'',college:'',program:''});
 const [message,setMessage]=useState('');
 const [lockUntil,setLockUntil]=useState('');
 const [error,setError]=useState('');
 const session=useRef(0);
 const saveIntent=useRef(null);

 useEffect(()=>{
  let mounted=true;
  const refresh=async()=>{
   const version=++session.current;
   saveIntent.current=null;
   setState('loading');setRole('');setPlan({title:'我的推免志愿',choices:[]});setDraft({institution:'',college:'',program:''});setMessage('');setError('');
   try{
    const mode=await api('/api/v1/account-auth-mode');
    if(!mounted||version!==session.current)return;
    if(mode.mode!=='account'&&mode.mode!=='synthetic')throw new Error('invalid authentication mode');
    if(mode.mode==='account'){
     try{const account=await api('/api/v1/accounts/me');if(!mounted||version!==session.current)return;if(account.role!=='student'){setRole(account.role);setState(account.role==='teacher'?'wrong-role':'login');return;}}
     catch(err){if(!mounted||version!==session.current)return;if(err.status===401){setState('login');return;}throw err;}
    }
    try{const saved=await api('/api/v1/student-volunteer-plans/me');if(mounted&&version===session.current){setPlan(saved);setState('ready');}}
    catch(err){if(!mounted||version!==session.current)return;if(err.status===404)setState('ready');else if(err.status===401)setState('login');else throw err;}
   }catch{if(mounted&&version===session.current)setState('error');}
  };
  const onVisibility=()=>{if(globalThis.document?.visibilityState==='visible')void refresh();};
  const onPageShow=event=>{if(event.persisted)void refresh();};
  globalThis.document?.addEventListener('visibilitychange',onVisibility);
  globalThis.window?.addEventListener('pageshow',onPageShow);
  void refresh();
  return()=>{mounted=false;session.current++;globalThis.document?.removeEventListener('visibilitychange',onVisibility);globalThis.window?.removeEventListener('pageshow',onPageShow);};
 },[]);

 function addChoice(event){
  event.preventDefault();
  if(lockUntil){setError('方案已提交，48 小时锁定期内不能修改。');return;}
  if(plan.choices.length>=3){setError('官方填报最多 3 个平行志愿，请先移除一项。');return;}
  const next={institution:draft.institution.trim(),college:draft.college.trim(),program:draft.program.trim()};
  if(!next.institution||!next.program){setError('请填写学校和专业/项目。');return;}
  if(plan.choices.some(choice=>choice.institution===next.institution&&choice.college===next.college&&choice.program===next.program)){setError('该学校、学院和项目已在方案中。');return;}
  setPlan(previous=>({...previous,choices:[...previous.choices,next]}));
  setDraft({institution:'',college:'',program:''});setError('');setMessage('已加入方案，请保存后保留本次调整。');
 }
 function move(index,delta){
  const target=index+delta;if(target<0||target>=plan.choices.length)return;
  const choices=[...plan.choices];[choices[index],choices[target]]=[choices[target],choices[index]];setPlan(previous=>({...previous,choices}));setMessage('顺序已调整，请保存后保留本次调整。');
 }
 async function save(event){
  event.preventDefault();const version=session.current;setError('');setMessage('');
  const payload={title:plan.title,choices:plan.choices.map(({institution,college,program})=>({institution,college,program}))};
  const serialized=JSON.stringify(payload);
  if(!saveIntent.current||saveIntent.current.serialized!==serialized)saveIntent.current={serialized,key:crypto.randomUUID()};
  const intent=saveIntent.current;
  try{const saved=await api('/api/v1/student-volunteer-plans/me','PUT',payload,{'Idempotency-Key':intent.key});if(version!==session.current)return;setMessage(`方案已保存（第${saved.version}版）。`);setState('ready');}
  catch(err){if(version!==session.current)return;
   if(err.status===409&&err.data&&err.data.lock_until){setLockUntil(err.data.lock_until);setError('方案已提交，48 小时锁定期内不能修改；解锁时间 '+new Date(err.data.lock_until).toLocaleString('zh-CN')+'。');return;}
   if(err.status===409){setError('官方填报最多 3 个平行志愿。');return;}
   setError(err.status===401?'登录状态已失效，请重新登录。':err.status===400?'方案内容不符合要求，请检查标题和志愿项。':'保存失败，请稍后重试。');}
 }

 let content;
 if(state==='loading')content=h('p',{role:'status'},'正在读取你的志愿方案…');
 else if(state==='login')content=h('section',{className:'simulation-panel'},h('h2',null,'登录后开始模拟'),h('p',null,'请先进入背景定位完成登录，再回来管理自己的志愿方案。'),h('a',{href:'/positioning'},'前往背景定位'));
 else if(state==='wrong-role')content=h('section',{className:'simulation-panel'},h('p',null,'教师账号不能编辑学生志愿方案。'),h('a',{href:'/teacher-documents'},'前往教师资料管理'));
 else if(state==='error')content=h('section',{className:'simulation-panel'},h('p',{role:'alert'},'暂时无法读取志愿方案。请检查服务后重试。'),h('button',{type:'button',onClick:()=>window.location.reload()},'重试'));
 else content=h(React.Fragment,null,
  h('section',{className:'simulation-panel'},
   h('h2',null,'整理志愿方案'),
   h('p',{className:'data-note'},'演练环境，不连接学信网，填写内容不会提交到任何官方系统。'),
   h('p',null,'添加目标院校、学院和专业，使用上下按钮调整顺序。方案与账号关联，学生本人可编辑，授权教师可查看。'),
   h('label',null,'方案名称',h('input',{value:plan.title,onChange:event=>setPlan(previous=>({...previous,title:event.target.value})),maxLength:80,required:true})),
   h('form',{className:'simulation-choice-form',onSubmit:addChoice},
    h('label',null,'院校',h('input',{value:draft.institution,maxLength:80,onChange:event=>setDraft(previous=>({...previous,institution:event.target.value})),required:true})),
    h('label',null,'学院（可选）',h('input',{value:draft.college,maxLength:80,onChange:event=>setDraft(previous=>({...previous,college:event.target.value}))})),
    h('label',null,'专业 / 项目',h('input',{value:draft.program,maxLength:120,onChange:event=>setDraft(previous=>({...previous,program:event.target.value})),required:true})),
    h('button',{type:'submit',disabled:Boolean(lockUntil)||plan.choices.length>=3},'加入志愿')),
   plan.choices.length?h('ol',{className:'simulation-choices'},...plan.choices.map((choice,index)=>h('li',{key:`${choice.institution}-${choice.college}-${choice.program}`},h('span',null,`${choice.institution}${choice.college?` · ${choice.college}`:''} · ${choice.program}`),h('span',{className:'choice-actions'},h('button',{type:'button',onClick:()=>move(index,-1),disabled:index===0||Boolean(lockUntil),'aria-label':`上移第${index+1}项`},'上移'),h('button',{type:'button',onClick:()=>move(index,1),disabled:index===plan.choices.length-1||Boolean(lockUntil),'aria-label':`下移第${index+1}项`},'下移'),h('button',{type:'button',onClick:()=>setPlan(previous=>({...previous,choices:previous.choices.filter((_,i)=>i!==index)}))},'移除'))))):h('p',null,'还没有添加志愿项。'),
   lockUntil?h('p',{role:'status'},'方案处于 48 小时锁定期，解锁时间 '+new Date(lockUntil).toLocaleString('zh-CN')+'。'):h('button',{type:'button',onClick:save,disabled:plan.choices.length===0},'保存方案'),
   message&&h('p',{role:'status'},message),error&&h('p',{role:'alert'},error)),
  h('aside',{className:'simulation-note'},h('h2',null,'参考说明'),h('p',null,'仅代表大体区间，具体去向还需考量个人能力等其他因素，仅作参考。')));

 return h('main',{className:'portal'},h('header',{className:'portal-header'},h('div',null,h('p',{className:'portal-kicker'},'学生服务平台'),h('h1',null,'推免志愿模拟'),h('p',null,'保存目标院校与专业，调整申请顺序。')),h('nav',{className:'utility-nav'},h('a',{href:'/'},'系统状态'))),h(StudentNav,{active:'simulation'}),h(StudentPrivacyNotice),content,h('footer',null,'志愿方案按账号保存'));
}
