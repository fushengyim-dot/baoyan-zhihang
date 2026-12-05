import {newIdempotencyKey} from './idempotency.mjs';
import React,{useEffect,useRef,useState} from 'react';
import {StudentNav} from './StudentNav.mjs';
import {goLogin} from './auth.mjs';
import {StudentPrivacyNotice} from './StudentPrivacyNotice.mjs';
import {scenarioTime,messageScenarioKind} from './scenarioTime.mjs';
import {activeStatuses,choiceStatusLabels as statusLabels,noticeStatusLabels as noticeStatus,choiceIsActive} from './simulationLabels.mjs';

const h=React.createElement;
const steps=[
 ['qualification','确认推免资格'],['notice','报名注意事项'],['personal','填写个人信息'],['fee','网上交费'],
 ['choices','我的志愿'],['interviews','我的复试通知'],['admissions','我的待录取通知'],['messages','我的消息'],
];
const stepLabel=id=>steps.find(item=>item[0]===id)?.[1]||'确认推免资格';
const initialStep=()=>{
 const value=globalThis.window?.location?.search?new URLSearchParams(globalThis.window.location.search).get('step'):'';
 return steps.some(item=>item[0]===value)?value:'qualification';
};
const emptyChoice={province:'北京市',institution:'北京大学',level:'硕士',college:'计算机学院',program:'计算机技术',study_mode:'全日制',research_direction:'不区分研究方向',advisor:'不区分导师'};
const emptyInfo={basic:{name:'',gender:'',birth_date:'',institution:'',major:'',grade:''},photo:{url:''},household:{province:'',city:'',address:''},study_work:{school:'',major:'',rank:'',work_experience:''},enrollment:{student_id:'',level:'本科',enrollment_year:2023,expected_graduation:''},contact:{phone:'',email:'',address:''},military:{status:'未入伍',service_years:''},other:{notes:''}};
const catalog={
 北京大学:{province:'北京市',colleges:{计算机学院:['计算机技术'],国际法学院:['法律（非法学）'],燕京学堂:['中国学']}},
 上海交通大学:{province:'上海市',colleges:{计算机学院:['计算机科学与技术'],人工智能学院:['人工智能']}},
 北京交通大学:{province:'北京市',colleges:{'计算机科学与技术学院':['计算机科学与技术']}},
};

async function api(path,method='GET',data,headers={}){
 const response=await fetch(path,{method,credentials:'same-origin',headers:{...(data?{'Content-Type':'application/json'}:{}),...headers},body:data?JSON.stringify(data):undefined});
 const body=await response.json();
 if(!response.ok){const error=new Error(body.message||body.data?.message||'请求失败');error.status=response.status;error.data=body.data||null;throw error;}
 return body.data;
}

function mergeInfo(info){return {...emptyInfo,...info,basic:{...emptyInfo.basic,...info?.basic},photo:{...emptyInfo.photo,...info?.photo},household:{...emptyInfo.household,...info?.household},study_work:{...emptyInfo.study_work,...info?.study_work},enrollment:{...emptyInfo.enrollment,...info?.enrollment},contact:{...emptyInfo.contact,...info?.contact},military:{...emptyInfo.military,...info?.military},other:{...emptyInfo.other,...info?.other}};}
function canModify(choice,now){return choiceIsActive(choice)&&(!choice.unlock_at||new Date(choice.unlock_at).getTime()<=now.getTime());}
function remainingText(choice,now){
 if(!choiceIsActive(choice))return statusLabels[choice.status]||choice.status;
 if(choice.unlock_at){
  const seconds=Math.max(0,Math.floor((new Date(choice.unlock_at).getTime()-now.getTime())/1000));
  if(seconds>0){const hours=Math.floor(seconds/3600),minutes=Math.floor(seconds%3600/60);return `${statusLabels[choice.status]||choice.status}（剩余 ${hours} 小时 ${minutes} 分可修改）`;}
  return `${statusLabels[choice.status]||choice.status}（可修改）`;
 }
 return `${statusLabels[choice.status]||choice.status}（可修改）`;
}

export function VolunteerSimulation(){
 const [authState,setAuthState]=useState('loading');
 const [role,setRole]=useState('');
 const [document,setDocument]=useState(null);
 const [step,setStep]=useState(initialStep);
 const [draft,setDraft]=useState({...emptyChoice});
 const [personal,setPersonal]=useState(emptyInfo);
 const [adding,setAdding]=useState(false);
 const [editingID,setEditingID]=useState('');
 const [busy,setBusy]=useState(false);
 const [error,setError]=useState('');
 const [notice,setNotice]=useState('');
 const [now,setNow]=useState(()=>new Date());
 const session=useRef(0);
 const busyRef=useRef(false);
 const actionKeys=useRef(new Map());

 function selectStep(next){
  setStep(next);setAdding(false);setEditingID('');setError('');
  if(globalThis.window?.history?.pushState){const url='/simulation?step='+next;globalThis.window.history.pushState({step:next},'',url);}
 }
 function applyDocument(next){setDocument(next);setPersonal(mergeInfo(next.personal_info));}
 async function refresh(){
  const version=++session.current;setAuthState('loading');setError('');setNotice('');
  try{
   const mode=await api('/api/v1/account-auth-mode');if(version!==session.current)return;
   if(mode.mode==='account'){
    try{const account=await api('/api/v1/accounts/me');if(version!==session.current)return;setRole(account.role);if(account.role!=='student'){setAuthState(account.role==='teacher'?'wrong-role':'login');return;}}
    catch(err){if(err.status===401){setAuthState('login');goLogin();return;}throw err;}
   }
   const saved=await api('/api/v1/student-volunteer-system/me');if(version!==session.current)return;applyDocument(saved);setAuthState('ready');
  }catch{if(version===session.current)setAuthState('error');}
 }
 useEffect(()=>{
  void refresh();
  const timer=setInterval(()=>setNow(new Date()),30000);
  const onVisibility=()=>{if(globalThis.document?.visibilityState==='visible')void refresh();};
  const onPageShow=event=>{if(event.persisted)void refresh();};
  const onPopState=()=>{setStep(initialStep());setAdding(false);};
  globalThis.document?.addEventListener?.('visibilitychange',onVisibility);globalThis.window?.addEventListener?.('pageshow',onPageShow);globalThis.window?.addEventListener?.('popstate',onPopState);
  return()=>{session.current++;clearInterval(timer);globalThis.document?.removeEventListener?.('visibilitychange',onVisibility);globalThis.window?.removeEventListener?.('pageshow',onPageShow);globalThis.window?.removeEventListener?.('popstate',onPopState);};
 },[]);

 async function act(action,successMessage){
  if(busyRef.current)return null;
  busyRef.current=true;setBusy(true);setError('');setNotice('');
  try{
   const signature=JSON.stringify(action);
   const idempotencyKey=actionKeys.current.get(signature)||newIdempotencyKey();
   actionKeys.current.set(signature,idempotencyKey);
   const updated=await api('/api/v1/student-volunteer-system/me','POST',action,{'Idempotency-Key':idempotencyKey});
   actionKeys.current.delete(signature);
   applyDocument(updated);setNotice(successMessage);setAdding(false);setEditingID('');return updated;
  }catch(err){
   const reason=err.data?.reason||'';
   const message=err.data?.message||err.message;
   if(reason==='prerequisites_incomplete')selectStep('personal');
   setError(message+(err.data?.unlock_at?'；情境解锁时间 '+scenarioTime(err.data.unlock_at):''));
   if(err.status===401)setAuthState('login');
   return null;
  }finally{busyRef.current=false;setBusy(false);}
 }
 function updateDraft(key,value){
  const next={...draft,[key]:value};
  if(key==='institution'){
   const record=catalog[value];next.province=record?.province||'';next.college=Object.keys(record?.colleges||{})[0]||'';next.program=record?.colleges?.[next.college]?.[0]||'';
  }
  if(key==='college')next.program=catalog[draft.institution]?.colleges?.[value]?.[0]||'';
  setDraft(next);
 }
 function beginAdd(){setDraft({...emptyChoice});setEditingID('');setAdding(true);setError('');}
 function beginEdit(choice){
  if(!canModify(choice,now)){setError('该志愿仍在 48 小时锁定期，不能修改。');return;}
  setDraft({province:choice.province,institution:choice.institution,level:choice.level,college:choice.college,program:choice.program,study_mode:choice.study_mode,research_direction:choice.research_direction,advisor:choice.advisor});
  setEditingID(choice.id);setAdding(true);setError('');
 }
 async function prefillProfile(){
  setError('');
  try{
   const profile=await api('/api/v1/student-profiles/me');
   setPersonal(previous=>({...previous,basic:{...previous.basic,institution:profile.institution||previous.basic.institution,major:profile.major||previous.basic.major,grade:String(profile.grade||previous.basic.grade)},study_work:{...previous.study_work,school:profile.institution||previous.study_work.school,major:profile.major||previous.study_work.major,rank:profile.summary||previous.study_work.rank}}));
   setNotice('已从背景定位档案预填，请核对后保存。');
  }catch(err){setError(err.status===404?'还没有背景定位档案，请先手动填写。':'档案读取失败，请手动填写。');}
 }
 function updatePersonal(section,key,value){setPersonal(previous=>({...previous,[section]:{...previous[section],[key]:value}}));}

 if(authState==='loading')return h('main',{className:'portal'},h('p',{role:'status'},'正在读取推免演练系统…'));
 if(authState==='login')return h('main',{className:'portal'},h(StudentNav,{active:'simulation'}),h('section',{className:'simulation-panel'},h('h2',null,'登录后开始模拟'),h('p',null,'请先进入背景定位完成登录，再回来使用推免演练系统。'),h('a',{href:'/positioning'},'前往背景定位')));
 if(authState==='wrong-role')return h('main',{className:'portal'},h('section',{className:'simulation-panel'},h('p',null,'教师账号不能编辑学生志愿方案。'),h('a',{href:'/teacher-documents'},'前往资料入库')));
 if(authState==='error'||!document)return h('main',{className:'portal'},h('section',{className:'simulation-panel'},h('p',{role:'alert'},'暂时无法读取推免演练系统。'),h('button',{type:'button',onClick:()=>void refresh()},'重试')));

 const activeChoices=document.choices.filter(choiceIsActive);
 const accepted=document.choices.some(choice=>choice.status==='admission_accepted');
 const currentScenarioDay=document.admission_notices.length?'2026/9/24':document.interview_notices.length?'2026/9/22':'2026/9/21';
 const currentScenarioStage=document.admission_notices.length?'待录取确认阶段':document.interview_notices.length?'复试通知阶段':'志愿填报阶段';
 const notices=kind=>{
  const isInterview=kind==='interview_notices';
  const responseAction=isInterview?'respond_interview':'respond_admission';
  const timing=isInterview
   ?'演练：点击「模拟发复试通知」后直接跳到本页，可立即确认。正式：2027年推免于 2026年9月22日8:00 起可确认复试通知；招生单位审核志愿后分批发送，并非提交志愿后必然秒到。'
   :'演练：确认复试后可立即模拟发出待录取通知。正式：2027年推免于 2026年9月24日14:00 起可确认待录取通知；须通过复试并由招生单位发送，具体以院校通知为准。';
  const list=document[kind].length?h('div',{className:'mock-notice-list'},...document[kind].map(item=>h('article',{className:'mock-notice',key:item.id},
   h('div',null,h('strong',null,item.institution),h('p',null,`${item.college} · ${item.program}`),h('p',{className:'meta'},`情境发送时间：${scenarioTime(item.created_at,isInterview?'interview':'admission')}`)),
   h('div',{className:'mock-notice-actions'},
    h('span',{className:'status-pill'},noticeStatus[item.status]||item.status),
    item.status==='pending'&&h(React.Fragment,null,
     h('button',{type:'button',disabled:busy,onClick:()=>void act({action:responseAction,choice_id:item.choice_id,response:'accept'},isInterview?'已确认参加复试（演练）':'已接受待录取通知（演练）')},isInterview?'确认参加':'接受待录取'),
     h('button',{type:'button',className:'secondary-button',disabled:busy,onClick:()=>void act({action:responseAction,choice_id:item.choice_id,response:'reject'},'已拒绝该通知（演练）')},'拒绝'))))))
   :h('p',{className:'empty-state'},isInterview?'暂无复试通知。可在「我的志愿」中模拟招生单位发通知。':'暂无待录取通知。只能接受一条待录取通知。');
  return h(React.Fragment,null,h('div',{className:'formal-timing'},h('strong',null,'演练节奏与正式时间'),h('p',null,timing)),list);
 }

 let panel;
 if(step==='qualification'){
  const timeline=[['确认推免资格',document.qualification.confirmed],['填报个人信息',!!document.personal_info.basic?.name],['填报志愿',document.choices.length>0],['确认复试通知',document.interview_notices.some(item=>item.status==='accepted')],['参加复试',document.choices.some(choice=>choice.status==='interview_confirmed')||document.interview_notices.some(item=>item.status==='accepted')],['确认待录取结果',accepted]];
  panel=h(React.Fragment,null,h('div',{className:'mock-alert info'},document.qualification.eligible?'已查询到本人推免资格（演练数据）。':'暂未查询到推免资格。'),h('button',{type:'button',disabled:busy||document.qualification.confirmed,onClick:()=>void act({action:'confirm_qualification'},'推免资格已确认（演练）')},document.qualification.confirmed?'资格已确认':'确认本人推免资格'),h('h3',null,'六步流程：优秀本科毕业生免试攻读研究生报名流程'),h('ol',{className:'flow-timeline'},...timeline.map(([label,done],index)=>h('li',{className:done?'done':'',key:label},h('span',null,index+1),h('strong',null,label),h('small',null,done?'已完成':'待办理')))));
 }else if(step==='notice'){
  const items=['可同时填报三个平行志愿，不分主次。','每个志愿提交后 48 小时内不允许修改，招生单位明确拒绝时可立即重新填报。','收到复试通知后，应在招生单位规定时间内确认是否参加。','收到待录取通知后，只能接受其中一条。','本页面为演练环境，所有操作仅用于熟悉流程。'];
  panel=h(React.Fragment,null,h('ol',{className:'notice-list'},...items.map((item,index)=>h('li',{key:item},h('span',null,index+1),item))),h('label',{className:'acknowledge-row'},h('input',{type:'checkbox',checked:document.acknowledged,onChange:()=>void act({action:'acknowledge'},'已阅读报名注意事项')}),'我已阅读并知悉以上注意事项'),document.acknowledged&&h('p',{className:'success-text'},'已完成阅读确认。'));
 }else if(step==='personal'){
  const input=(section,key,label,type='text',required=false)=>h('label',null,label,h('input',{type,value:personal[section]?.[key]??'',required,onChange:event=>updatePersonal(section,key,type==='number'?Number(event.target.value):event.target.value)}));
  const section=(title,...fields)=>h('section',{className:'personal-section',key:title},h('h3',null,title),h('div',{className:'personal-grid'},...fields));
  panel=h('form',{className:'personal-form',onSubmit:event=>{event.preventDefault();void act({action:'save_personal_info',personal_info:personal},'个人信息已保存')}},
   h('div',{className:'section-actions'},h('button',{type:'button',className:'secondary-button',onClick:()=>void prefillProfile()},'从背景定位档案预填'),h('button',{type:'submit',disabled:busy},'保存个人信息')),
   section('1. 基本信息',input('basic','name','姓名','text',true),input('basic','gender','性别'),input('basic','birth_date','出生日期','date'),input('basic','institution','本科院校','text',true),input('basic','major','本科专业','text',true),input('basic','grade','年级')),
   section('2. 个人照片',input('photo','url','照片地址（演练，可留空）','url'),h('p',{className:'field-note'},'演练版本只保存照片地址，不上传真实证件照。')),
   section('3. 户籍信息',input('household','province','户籍所在省','text',true),input('household','city','户籍所在市'),input('household','address','详细地址')),
   section('4. 学习工作信息',input('study_work','school','学习单位','text',true),input('study_work','major','专业'),input('study_work','rank','成绩 / 排名概况'),input('study_work','work_experience','工作经历')),
   section('5. 学籍学历信息',input('enrollment','student_id','学号','text',true),input('enrollment','level','学历层次','text',true),input('enrollment','enrollment_year','入学年份','number',true),input('enrollment','expected_graduation','预计毕业日期','date')),
   section('6. 联系信息',input('contact','phone','手机号码','tel',true),input('contact','email','电子邮箱','email',true),input('contact','address','通讯地址')),
   section('7. 入伍信息',input('military','status','入伍情况'),input('military','service_years','服役年限')),
   section('8. 其他信息',h('label',null,'备注',h('textarea',{rows:4,value:personal.other.notes,onChange:event=>updatePersonal('other','notes',event.target.value)}))),
   h('button',{type:'submit',disabled:busy},'保存个人信息'));
 }else if(step==='fee'){
  panel=h(React.Fragment,null,h('dl',{className:'detail-meta'},h('dt',null,'演练费用'),h('dd',null,`¥ ${document.fee.amount}`),h('dt',null,'支付状态'),h('dd',null,document.fee.paid?'已支付（演练）':'待支付'),document.fee.paid_at&&h(React.Fragment,null,h('dt',null,'情境支付时间'),h('dd',null,scenarioTime(document.fee.paid_at)))),h('button',{type:'button',disabled:busy||document.fee.paid,onClick:()=>void act({action:'pay_fee'},'模拟支付已完成（未发生真实扣款）')},document.fee.paid?'已完成模拟支付':'模拟支付（演练）'),h('p',{className:'field-note'},'仅记录演练状态，不连接支付平台，不发生真实扣款。'));
 }else if(step==='choices'){
  const addDisabled=activeChoices.length>=3||accepted||busy;
  const currentChoices=document.choices.filter(choice=>choiceIsActive(choice)||choice.status==='admission_accepted');
  const historyChoices=document.choices.filter(choice=>!choiceIsActive(choice)&&choice.status!=='admission_accepted');
  const rowsFor=items=>items.length?items.map(choice=>{
   const advanceButtons=[
    choice.status==='waiting_interview'&&h('button',{key:'interview',type:'button',disabled:busy,onClick:async()=>{const updated=await act({action:'interview_notice',choice_id:choice.id},'已模拟招生单位发出复试通知，请立即查看');if(updated)selectStep('interviews');}},'模拟发复试通知'),
    choice.status==='interview_confirmed'&&h('button',{key:'admission',type:'button',disabled:busy,onClick:async()=>{const updated=await act({action:'admission_notice',choice_id:choice.id},'已模拟招生单位发出待录取通知，请立即查看');if(updated)selectStep('admissions');}},'模拟发待录取通知'),
    choiceIsActive(choice)&&h('button',{key:'reject',type:'button',disabled:busy,onClick:()=>void act({action:'institution_rejection',choice_id:choice.id},'已模拟招生单位拒绝，名额已释放')},'模拟院校拒绝'),
   ].filter(Boolean);
   return h('tr',{key:choice.id},
    h('td',null,choice.institution),h('td',null,choice.college),h('td',null,choice.program),h('td',null,choice.study_mode),h('td',null,choice.research_direction),h('td',null,remainingText(choice,now),h('small',{className:'choice-time'},choice.submitted_at?`情境提交：${scenarioTime(choice.submitted_at)}`:'情境提交：2026/9/21 09:00:00（旧档案补录）'),choiceIsActive(choice)&&choice.unlock_at&&h('small',{className:'choice-time'},`情境解锁：${scenarioTime(choice.unlock_at)}`)),
    h('td',{className:'choice-actions'},
     choiceIsActive(choice)&&h(React.Fragment,null,
      h('button',{type:'button',className:'text-button',disabled:busy||!canModify(choice,now),onClick:()=>beginEdit(choice)},'修改'),
      h('button',{type:'button',className:'text-button',disabled:busy||!canModify(choice,now),onClick:()=>void act({action:'withdraw_choice',choice_id:choice.id},'志愿已撤销，名额已释放')},'撤销')),
     advanceButtons.length?h('details',{className:'simulation-advance'},h('summary',null,'演练推进'),...advanceButtons):h('span',{className:'field-note'},'仅留档')));
  }):[h('tr',{key:'empty'},h('td',{colSpan:7,className:'empty-cell'},'尚未填报志愿，请点击「填报 / 添加志愿」。'))];
  const tableFor=items=>h('div',{className:'table-scroll'},h('table',{className:'volunteer-table'},
   h('thead',null,h('tr',null,...['单位名称','院系所','专业名称','学习方式','研究方向','状态','操作'].map(label=>h('th',{key:label},label)))),
   h('tbody',null,...rowsFor(items))));
  const editor=adding&&h('form',{className:'choice-editor',onSubmit:event=>{event.preventDefault();void act({action:'submit_choice',choice_id:editingID,choice:draft},editingID?'志愿已修改并重新计算 48 小时锁定期':'志愿已提交，48 小时内不可修改')}},
   h('h3',null,editingID?'修改志愿':'推免志愿 · 填报 / 添加志愿'),
   h('label',null,'招生单位所在省市',h('select',{value:draft.province,onChange:event=>updateDraft('province',event.target.value)},...['北京市','上海市'].map(value=>h('option',{key:value,value},value)))),
   h('label',null,'招生单位',h('select',{value:draft.institution,onChange:event=>updateDraft('institution',event.target.value)},...Object.keys(catalog).map(value=>h('option',{key:value,value},value)))),
   h('label',null,'选择申请层次',h('select',{value:draft.level,onChange:event=>updateDraft('level',event.target.value)},h('option',{value:'硕士'},'硕士'),h('option',{value:'博士'},'博士'))),
   h('label',null,'院系所',h('select',{value:draft.college,onChange:event=>updateDraft('college',event.target.value)},...Object.keys(catalog[draft.institution]?.colleges||{}).map(value=>h('option',{key:value,value},value)))),
   h('label',null,'专业名称',h('select',{value:draft.program,onChange:event=>updateDraft('program',event.target.value)},...(catalog[draft.institution]?.colleges?.[draft.college]||[]).map(value=>h('option',{key:value,value},value)))),
   h('label',null,'学习方式',h('select',{value:draft.study_mode,onChange:event=>updateDraft('study_mode',event.target.value)},h('option',{value:'全日制'},'全日制'),h('option',{value:'非全日制'},'非全日制'))),
   h('label',null,'研究方向',h('input',{value:draft.research_direction,maxLength:120,onChange:event=>updateDraft('research_direction',event.target.value)})),
   h('label',null,'导师',h('input',{value:draft.advisor,maxLength:120,onChange:event=>updateDraft('advisor',event.target.value)})),
   h('p',{className:'field-note'},'演练选择项来自本系统可核验院校目录，不代表院校当年实际开放专业。'),
   h('div',{className:'form-actions'},h('button',{type:'submit',disabled:busy},editingID?'保存修改':'提交志愿'),h('button',{type:'button',className:'secondary-button',onClick:()=>{setAdding(false);setEditingID('');}},'取消')));
  panel=h(React.Fragment,null,
   h('div',{className:'section-heading-row'},h('div',null,h('p',null,'最多可填报 3 个平行志愿（不分主次）')),h('button',{type:'button',disabled:addDisabled,onClick:beginAdd},'填报 / 添加志愿')),
   addDisabled&&!accepted&&h('p',{className:'field-note'},'最多填报 3 个平行志愿；被拒或撤销后可释放名额。'),
   h('section',{className:'choice-group'},h('div',{className:'choice-group-heading'},h('h3',null,'当前志愿'),h('p',null,accepted?'已接受待录取，本次演练流程已结束。':`当前有效志愿 ${activeChoices.length}/3`)),tableFor(currentChoices)),
   historyChoices.length>0&&h('section',{className:'choice-group history-group'},h('h3',null,'历史记录（不占用 3 个平行志愿名额）'),h('p',{className:'field-note'},'已拒绝、已撤销或已结束的记录只用于回看，不计入当前志愿数量。'),tableFor(historyChoices)),editor);
 }else if(step==='interviews')panel=notices('interview_notices');
 else if(step==='admissions')panel=notices('admission_notices');
 else if(step==='messages')panel=h('div',{className:'mock-messages'},document.messages.length?[...document.messages].reverse().map(item=>h('article',{key:item.id},h('p',null,item.text),h('time',null,`情境时间：${scenarioTime(item.created_at,messageScenarioKind(item.text))}`))):h('p',{className:'empty-state'},'暂无系统消息。'));

 return h('main',{className:'portal volunteer-system'},h('header',{className:'portal-header'},h('div',null,h('p',{className:'portal-kicker'},'学生服务平台'),h('h1',null,'推免服务系统 · 流程演练'),h('p',null,'按官方流程熟悉资格确认、个人信息、志愿与通知操作。')),h('nav',{className:'utility-nav'},h('a',{href:'/'},'系统状态'))),h(StudentNav,{active:'simulation'}),h(StudentPrivacyNotice),
  h('div',{className:'mock-banner'},h('strong',null,'演练环境，不连接学信网，填写内容不会提交到任何官方系统。')),
  h('section',{className:'scenario-clock','aria-label':'推免演练情境时间'},h('div',null,h('strong',null,`2027年推免演练 · 当前情境：${currentScenarioDay} · ${currentScenarioStage}`),h('p',null,'志愿填报 9月21日 9:00 ｜ 复试确认 9月22日 8:00 起 ｜ 待录取确认 9月24日 14:00 起')),h('p',null,'页面日期均为虚拟情境时间；演练操作即时生效，48 小时锁定仍逐条真实计时。')),
  h('div',{className:'mock-layout'},h('aside',{className:'mock-sidebar'},h('div',{className:'mock-system-name'},'推免服务系统',h('span',null,'演练版')),h('nav',{'aria-label':'推免流程栏目'},...steps.map(([id,label],index)=>h('button',{type:'button',key:id,className:step===id?'active':'',onClick:()=>selectStep(id)},`${index+1}. ${label}`)))),
   h('section',{className:'mock-workspace'},h('nav',{className:'breadcrumb','aria-label':'当前位置'},'首页　›　',stepLabel(step)),h('h2',null,stepLabel(step)),panel,error&&h('p',{role:'alert',className:'mock-error'},error),notice&&h('p',{role:'status',className:'mock-success'},notice))),
  h('footer',null,'志愿与流程状态按账号保存；所有招生单位动作均为演练模拟'));
}
