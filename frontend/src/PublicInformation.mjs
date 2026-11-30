import React, {useEffect, useMemo, useState} from 'react';
import {StudentNav} from './StudentNav.mjs';
import {StudentPrivacyNotice} from './StudentPrivacyNotice.mjs';

const h=React.createElement;
const modes=[['directory','院校库'],['direct','直接检索'],['calendar','日历']];
const emptyFilters={institution:'',college:'',expected_publish_from:'',expected_publish_to:''};
const entryStatus={closed:'本年度报名已截止',open:'报名进行中',pending:'待发布'};

async function readData(url){
 const response=await fetch(url,{signal:AbortSignal.timeout(5000)});
 const body=await response.json();
 if(!response.ok||body.code!=='OK')throw new Error('request failed');
 return body.data;
}

async function recordSearchActivity(resultCount){
 const key=globalThis.crypto?.randomUUID?.()||`${Date.now()}-${Math.random().toString(36).slice(2)}`;
 const response=await fetch('/api/v1/student-interactions/information-search',{
  method:'POST',credentials:'same-origin',headers:{'Content-Type':'application/json','Idempotency-Key':key},
  body:JSON.stringify({result_count:resultCount}),signal:AbortSignal.timeout(5000),
 });
 if(response.status===401||response.status===403)return false;
 if(!response.ok)return true;
 return false;
}

export function InformationPage(){
 const section='information';
 const [mode,setMode]=useState('directory');
 const [institutions,setInstitutions]=useState([]);
 const [catalogItems,setCatalogItems]=useState([]),[catalogState,setCatalogState]=useState('loading'),[catalogRetry,setCatalogRetry]=useState(0);
 const [directoryState,setDirectoryState]=useState('loading');
 const [directoryRetry,setDirectoryRetry]=useState(0);
 const [directorySearch,setDirectorySearch]=useState('');
 const [institutionDetail,setInstitutionDetail]=useState(null);
 const [collegeView,setCollegeView]=useState(null);
 const [filters,setFilters]=useState({...emptyFilters});
 const [applied,setApplied]=useState({...emptyFilters});
 const [page,setPage]=useState(null);
 const [selectedInfo,setSelectedInfo]=useState(null);
 const [searchState,setSearchState]=useState('loading');
 const [searchRetry,setSearchRetry]=useState(0);
 const [activityWarning,setActivityWarning]=useState(false);
 const [calendarMonth,setCalendarMonth]=useState(()=>{const now=new Date();return `${now.getFullYear()}-${String(now.getMonth()+1).padStart(2,'0')}`;});
 const [calendarData,setCalendarData]=useState(null);
 const [calendarState,setCalendarState]=useState('loading');
 const [calendarRetry,setCalendarRetry]=useState(0);
 const [selectedCalendarDay,setSelectedCalendarDay]=useState('');

 useEffect(()=>{
  let active=true;
  setDirectoryState('loading');
  readData('/api/v1/public-institutions').then(items=>{
   if(active){setInstitutions(items);setDirectoryState(items.length?'ready':'empty');}
  }).catch(()=>{if(active)setDirectoryState('error');});
  return()=>{active=false;};
 },[directoryRetry]);

 useEffect(()=>{if(mode!=='catalog')return;let active=true;setCatalogState('loading');readData('/api/v1/public-catalog').then(items=>{if(active){setCatalogItems(items);setCatalogState(items.length?'ready':'empty')}}).catch(()=>{if(active)setCatalogState('error')});return()=>{active=false}},[mode,catalogRetry]);

 useEffect(()=>{
  if(section!=='information'||mode!=='direct'||selectedInfo)return;
  let active=true;
  setSearchState('loading');
  const params=new URLSearchParams();
  for(const [key,value] of Object.entries(applied))if(value)params.set(key,value);
  readData('/api/v1/public-information?'+params).then(result=>{
   if(active){setPage(result);setSearchState(result.items.length?'ready':'empty');setActivityWarning(false);}
   if(active)recordSearchActivity(result.items.length).then(warn=>{if(active&&warn)setActivityWarning(true);}).catch(()=>{if(active)setActivityWarning(true);});
  }).catch(()=>{if(active)setSearchState('error');});
  return()=>{active=false;};
 },[section,mode,selectedInfo,applied,searchRetry]);

 useEffect(()=>{
  if(section!=='information'||mode!=='calendar')return;
  let active=true;
  setCalendarState('loading');
  readData('/api/v1/public-information/calendar?month='+encodeURIComponent(calendarMonth)).then(result=>{
   if(active){setCalendarData(result);setCalendarState('ready');setSelectedCalendarDay(previous=>previous.startsWith(calendarMonth)?previous:(result.days[0]?.date||calendarMonth+'-01'));}
  }).catch(()=>{if(active)setCalendarState('error');});
  return()=>{active=false;};
 },[section,mode,calendarMonth,calendarRetry]);

 const selectedInstitution=useMemo(()=>institutions.find(item=>item.name===filters.institution||item.aliases?.some(alias=>alias===filters.institution))||null,[institutions,filters.institution]);
 const visibleInstitutions=useMemo(()=>{
  const term=directorySearch.trim().toLocaleLowerCase();
  if(!term)return institutions;
  return institutions.filter(item=>[item.name,...(item.aliases||[])].some(name=>name.toLocaleLowerCase().includes(term)));
 },[institutions,directorySearch]);
 const update=(key,value)=>setFilters(previous=>({...previous,[key]:value}));

 async function openInstitution(item){
  setCollegeView(null);
  setInstitutionDetail({loading:true});
  try{
   const detail=await readData('/api/v1/public-institutions/'+encodeURIComponent(item.id));
   let directory=[];
   try{directory=await readData('/api/v1/public-institutions/'+encodeURIComponent(item.id)+'/colleges');}catch{directory=[];}
   setInstitutionDetail({...detail,collegeDirectory:directory});
  }catch{setInstitutionDetail({error:true});}
 }
 async function openCollege(college){
  setCollegeView({loading:true,college});
  const institutionID=institutionDetail?.id;
  try{setCollegeView({college,entries:await readData('/api/v1/public-institutions/'+encodeURIComponent(institutionID)+'/colleges/'+encodeURIComponent(college.id)+'/entries')});}
  catch{setCollegeView({college,error:true});}
 }
 async function openInformation(item){
  setSelectedInfo({loading:true});
  try{setSelectedInfo(await readData('/api/v1/public-information/'+encodeURIComponent(item.id)));}
  catch{setSelectedInfo({error:true});}
 }
 async function loadMore(){
  if(!page?.next_cursor)return;
  const params=new URLSearchParams();
  for(const [key,value] of Object.entries(applied))if(value)params.set(key,value);
  params.set('cursor',page.next_cursor);
  try{const next=await readData('/api/v1/public-information?'+params);setPage({...next,items:[...page.items,...next.items]});setActivityWarning(false);recordSearchActivity(next.items.length).then(warn=>{if(warn)setActivityWarning(true);}).catch(()=>setActivityWarning(true));}
  catch{setSearchState('error');}
 }

 const sectionNav=h(StudentNav,{active:section});
 const header=h('header',{className:'portal-header'},
  h('div',null,h('p',{className:'portal-kicker'},'学生服务平台'),h('h1',null,'信息服务'),h('p',null,'按院校浏览招生信息，也可以直接筛选。')),
  h('nav',{className:'utility-nav'},h('a',{href:'/'},'系统状态'),h('a',{href:'/status/details'},'状态详情'),h('button',{type:'button',onClick:()=>window.alert('登录与注册将在后续版本接入。')},'登录 / 注册')));

 let content;
 if(section!=='information'){
  content=h('section',{className:'plain-panel'},h('p',null,'此栏目暂不可用。'));
 }else{
  const modeNav=h('nav',{className:'mode-nav','aria-label':'信息检索方式'},...modes.map(([id,label])=>h('button',{key:id,type:'button',className:mode===id?'active':'',onClick:()=>{setMode(id);setInstitutionDetail(null);setSelectedInfo(null);},'aria-current':mode===id?'page':undefined},label)));
  if(mode==='catalog'){
   const provenance={official:'院校或院系公开资料',public_case:'个人公开案例线索',organization_promotion:'机构宣传线索'};
   const items=catalogState==='ready'?catalogItems.map(item=>h('article',{className:'result-row',key:item.id},h('h3',null,`${({institution:'院校',program:'项目',mentor:'导师'})[item.kind]||'资料'} · ${item.name}`),h('p',{className:'meta'},`${item.institution}${item.college?' · '+item.college:''}`),h('p',null,item.summary),h('p',{className:'meta'},`${provenance[item.source_type]||'已审核资料'}：${item.source_title}${item.source_date?' · '+item.source_date:''}`),item.source_url&&h('a',{href:item.source_url,target:'_blank',rel:'noreferrer'},'查看来源'))):[];
   content=h(React.Fragment,null,modeNav,h('section',{className:'plain-panel'},h('p',{className:'data-note'},'这里展示教师审核发布的院校、项目与导师资料。公开案例和机构宣传仅为有来源标注的案例线索。'),catalogState==='loading'?h('p',{role:'status'},'正在读取已发布资料…'):catalogState==='error'?h('div',{role:'alert'},h('p',null,'资料暂时无法读取。'),h('button',{type:'button',onClick:()=>setCatalogRetry(value=>value+1)},'重试')):catalogState==='empty'?h('p',null,'目前还没有教师审核发布的资料。'):h('div',{className:'results'},...items)));
  }else if(mode==='calendar'){
   const [year,monthNumber]=calendarMonth.split('-').map(Number);
   const monthStart=new Date(year,monthNumber-1,1);
   const daysInMonth=new Date(year,monthNumber,0).getDate();
   const mondayOffset=(monthStart.getDay()+6)%7;
   const dayMap=new Map((calendarData?.days||[]).map(day=>[day.date,day.items]));
   const monthLabel=`${year}年${String(monthNumber).padStart(2,'0')}月`;
   const moveMonth=delta=>{const date=new Date(year,monthNumber-1+delta,1);setCalendarMonth(`${date.getFullYear()}-${String(date.getMonth()+1).padStart(2,'0')}`);setSelectedCalendarDay('');};
   const cellCount=Math.ceil((mondayOffset+daysInMonth)/7)*7;
   const cells=Array.from({length:cellCount},(_,index)=>{
    if(index<mondayOffset||index>=mondayOffset+daysInMonth)return h('span',{key:'blank-'+index,className:'calendar-blank','aria-hidden':'true'});
    const dayNumber=index-mondayOffset+1;
    const date=`${calendarMonth}-${String(dayNumber).padStart(2,'0')}`;
    const count=dayMap.get(date)?.length||0;
    return h('button',{key:date,type:'button',className:`calendar-day${count?' has-items':''}${selectedCalendarDay===date?' selected':''}`,onClick:()=>setSelectedCalendarDay(date),'aria-pressed':selectedCalendarDay===date,'aria-label':`${date}，${count}条预计发布信息`},h('span',null,String(dayNumber)),count>0&&h('small',null,`${count}条`));
   });
   const entries=dayMap.get(selectedCalendarDay)||[];
   content=h(React.Fragment,null,
    modeNav,
    h('section',{className:'calendar-panel'},
     h('div',{className:'calendar-toolbar'},
      h('button',{type:'button',className:'secondary-button',onClick:()=>moveMonth(-1),'aria-label':'上一个月'},'‹ 上个月'),
      h('h3',null,monthLabel),
      h('button',{type:'button',className:'secondary-button',onClick:()=>moveMonth(1),'aria-label':'下一个月'},'下个月 ›')),
     h('p',{className:'data-note'},'按预计发布时间查看招生信息；虚构演示日期不代表学校实际发布计划。'),
     calendarState==='loading'
      ? h('p',{role:'status'},'正在读取日历…')
      : calendarState==='error'
       ? h('div',{role:'alert'},h('p',null,'日历读取失败。'),h('button',{type:'button',onClick:()=>setCalendarRetry(value=>value+1)},'重试'))
       : h(React.Fragment,null,
        h('div',{className:'calendar-grid','aria-label':monthLabel},
         ...['一','二','三','四','五','六','日'].map((label,index)=>h('span',{key:'weekday-'+index,className:'calendar-weekday'},label)),
         ...cells),
        h('section',{className:'calendar-day-results','aria-live':'polite'},
         h('h3',null,selectedCalendarDay+' 的预计发布信息'),
         entries.length
          ? h('div',{className:'results'},...entries.map(entry=>h('article',{key:entry.id,className:'result-row'},
             h('h4',null,entry.institution_name),
             h('p',{className:'meta'},(entry.college_names||[]).join(' · ')),
             h('p',null,entry.title),
             h('a',{href:entry.registration_url,target:'_blank',rel:'noreferrer'},'报名入口（虚构演示链接）'))))
          : h('p',null,'这一天没有预计发布信息。')))));
  }else if(mode==='directory'&&institutionDetail){
   let detailContent;
   if(institutionDetail.loading){
    detailContent=h('p',{role:'status'},'正在读取院校资料…');
   }else if(institutionDetail.error){
    detailContent=h('div',{role:'alert'},h('p',null,'院校资料读取失败。'),h('button',{type:'button',onClick:()=>setInstitutionDetail(null)},'返回院校库'));
   }else{
    const head=[h('p',{key:'region',className:'meta'},institutionDetail.region),h('p',{key:'desc'},institutionDetail.description)];
    if(collegeView){
     const body=[h('button',{key:'back',type:'button',className:'text-button',onClick:()=>setCollegeView(null)},'← 返回学院列表'),h('h3',{key:'title'},(collegeView.college?.name||'学院')+' · 招生信息')];
     if(collegeView.loading){body.push(h('p',{key:'status',role:'status'},'正在读取该学院信息…'));}
     else if(collegeView.error){body.push(h('div',{key:'error',role:'alert'},h('p',null,'该学院信息读取失败。'),h('button',{type:'button',onClick:()=>openCollege(collegeView.college)},'重试')));}
     else if((collegeView.entries||[]).length===0){body.push(h('p',{key:'empty'},'该学院暂无可核验的招生信息。'));}
     else{
      body.push(h('div',{key:'results',className:'results'},...collegeView.entries.map(entry=>h('article',{className:'result-row',key:entry.id},
       h('h4',null,entry.title),
       h('p',{className:'meta'},entryStatus[entry.status]||entry.status||'状态未标注'),
       entry.source_url&&h('a',{href:entry.source_url,target:'_blank',rel:'noreferrer'},'查看来源'),
       h('p',{className:'meta'},'来源：'+(entry.source_title||'未标注')+'；核验日期：'+(entry.verified_at||'未记录'))))));
     }
     detailContent=h(React.Fragment,null,...head,...body);
    }else{
     const directory=institutionDetail.collegeDirectory||[];
     const collegeChildren=directory.length===0
      ? [...(institutionDetail.colleges||[])].map(college=>h('li',{key:college},college))
      : directory.map(college=>h('li',{key:college.id},
        h('button',{type:'button',className:'text-button',onClick:()=>openCollege(college)},college.name),
        h('p',{className:'meta'},college.year+' 年 · '+((college.entries||[]).length)+' 条招生信息')));
     detailContent=h(React.Fragment,null,...head,h('h3',null,'学院'),h('ul',{className:'plain-list'},...collegeChildren));
    }
   }
   content=h(React.Fragment,null,modeNav,h('section',{className:'plain-panel'},h('button',{type:'button',className:'text-button',onClick:()=>setInstitutionDetail(null)},'← 返回院校库'),h('h2',null,institutionDetail.name||'院校资料'),detailContent));
  }else if(mode==='directory'){
   content=h(React.Fragment,null,modeNav,h('section',{className:'directory-panel'},
    h('label',{className:'directory-search'},'查找院校',h('input',{type:'search',value:directorySearch,onChange:e=>setDirectorySearch(e.target.value),placeholder:'输入学校名称或简称'})),
    h('p',{className:'data-note'},'院校与报名信息均为虚构演示数据。'),
    directoryState==='loading'?h('p',{role:'status'},'正在读取院校库…'):directoryState==='error'?h('div',{role:'alert'},h('p',null,'院校库暂时不可用。'),h('button',{type:'button',onClick:()=>setDirectoryRetry(value=>value+1)},'重试')):visibleInstitutions.length===0?h('p',null,'没有找到院校。'):h('div',{className:'institution-list'},...visibleInstitutions.map(item=>h('article',{className:'institution-row',key:item.id},
     h('button',{type:'button',className:'institution-link',onClick:()=>openInstitution(item)},item.name),h('p',{className:'meta'},item.region+'　·　'+((item.college_count ?? item.colleges.length))+' 个院系'),h('p',null,item.description))))));
  }else if(selectedInfo){
   const detailContent=selectedInfo.loading?h('p',{role:'status'},'正在读取…'):selectedInfo.error?h('p',{role:'alert'},'详情读取失败，请返回后重试。'):h(React.Fragment,null,
    h('h2',null,selectedInfo.title),h('p',{className:'meta'},[selectedInfo.institution_name,...(selectedInfo.college_names||[])].join(' · ')),h('p',null,selectedInfo.body),
    h('dl',{className:'detail-meta'},h('dt',null,'预计发布时间'),h('dd',null,selectedInfo.expected_publication_on||'暂未估计'),h('dt',null,'来源'),h('dd',null,selectedInfo.source_title),h('dt',null,'来源标注日期'),h('dd',null,selectedInfo.source_published_on||'未提供'),h('dt',null,'报名入口'),h('dd',null,h('a',{href:selectedInfo.registration_url,target:'_blank',rel:'noreferrer'},'报名入口（虚构演示链接）')),
     h('dt',null,'数据说明'),h('dd',null,'预计日期和报名链接均为虚构演示数据，无真实来源')));
   content=h(React.Fragment,null,modeNav,h('section',{className:'plain-panel'},h('button',{type:'button',className:'text-button',onClick:()=>setSelectedInfo(null)},'← 返回列表'),detailContent));
  }else{
   const collegeOptions=selectedInstitution?.colleges||[];
   const form=h('form',{className:'search-form',onSubmit:e=>{e.preventDefault();setApplied({...filters});}},
    h('div',{className:'field-grid'},
     h('label',null,'学校',h('input',{list:'institution-suggestions',value:filters.institution,onChange:e=>setFilters(previous=>({...previous,institution:e.target.value,college:''})),maxLength:80,autoComplete:'off'}),
      h('datalist',{id:'institution-suggestions'},...institutions.flatMap(item=>[item.name,...(item.aliases||[])].map(name=>h('option',{key:item.id+'-'+name,value:name}))))),
     h('label',null,'学院',h('select',{value:filters.college,disabled:!selectedInstitution,onChange:e=>update('college',e.target.value)},h('option',{value:''},selectedInstitution?'全部学院':'请先选择学校'),...collegeOptions.map(college=>h('option',{key:college,value:college},college)))),
     h('label',null,'预计发布时间起',h('input',{type:'date',value:filters.expected_publish_from,onChange:e=>update('expected_publish_from',e.target.value)})),
     h('label',null,'预计发布时间止',h('input',{type:'date',value:filters.expected_publish_to,onChange:e=>update('expected_publish_to',e.target.value)}))),
    h('div',{className:'form-actions'},h('button',{type:'submit'},'检索'),h('button',{type:'button',className:'secondary-button',onClick:()=>{setFilters({...emptyFilters});setApplied({...emptyFilters});}},'清空')));
   const results=searchState==='loading'?h('p',{role:'status'},'正在检索…'):searchState==='error'?h('div',{role:'alert'},h('p',null,'检索暂时失败。'),h('button',{type:'button',onClick:()=>setSearchRetry(value=>value+1)},'重试')):searchState==='empty'?h('p',null,'没有找到符合条件的条目。'):h('div',{className:'results','aria-live':'polite'},...(page?.items||[]).map(({information:item,matched_terms:terms})=>h('article',{className:'result-row',key:item.id},
    h('button',{type:'button',className:'result-title',onClick:()=>openInformation(item)},item.title),h('p',{className:'meta'},[item.institution_name,...(item.college_names||[])].join(' · ')),h('p',null,item.body),h('p',{className:'meta'},'预计发布时间：'+(item.expected_publication_on||'暂未估计')+'　·　匹配：'+(terms||[]).join('、')))));
   content=h(React.Fragment,null,modeNav,form,h('p',{className:'data-note'},'按预计发布时间范围筛选招生信息；预计日期可能与实际发布时间不同。院校和报名入口均为虚构演示数据。'),activityWarning&&h('p',{role:'status',className:'data-note'},'检索已完成，但本次操作记录未能保存。'),results,page?.next_cursor&&h('button',{type:'button',className:'secondary-button',onClick:loadMore},'加载更多'));
  }
 }
 return h('main',{className:'portal'},header,sectionNav,h('div',{className:'section-heading'},h('h2',null,'信息检索')),h(StudentPrivacyNotice),content,h('footer',null,'演示版本 · 数据为虚构样例'));
}
