import {TeacherNav} from './TeacherNav.mjs';
import {LoginRequired,TeacherAccount} from './TeacherLogin.mjs';
import {goHome} from './auth.mjs';
import React,{useEffect,useRef,useState} from 'react';
import {newIdempotencyKey} from './idempotency.mjs';
const h=React.createElement;
const base='/api/v1/teacher-information/documents';
async function request(path,method='GET',body,headers={}){
 const options={method,credentials:'same-origin',headers};
 if(body!==undefined){options.body=body instanceof FormData?body:JSON.stringify(body);if(!(body instanceof FormData))options.headers={...headers,'Content-Type':'application/json'}}
 const response=await fetch(path,options);if(!response.ok){const error=new Error('request failed');error.status=response.status;throw error}const payload=await response.json();return payload.data;
}
const message=error=>error.status===401?'登录已失效，请重新登录。':error.status===403?'此操作仅限教师。':error.status===404?'资料不存在或不属于当前账号。':error.status===409?'资料状态已变化，请重新读取后操作。':error.status===400?'请检查文件格式、大小和来源地址是否符合要求。':'服务暂不可用；内容已保留，可以重试。';
const statusLabel={pending:'待审核',reviewed:'已审核',published:'已发布',withdrawn:'已撤回'};
export function TeacherDocuments(){
 const [account,setAccount]=useState(null),[loading,setLoading]=useState(true),[authError,setAuthError]=useState('');
 const [title,setTitle]=useState(''),[file,setFile]=useState(null),[id,setID]=useState(''),[review,setReview]=useState(null),[dirty,setDirty]=useState(false);
 const [busy,setBusy]=useState(false),[error,setError]=useState(''),[notice,setNotice]=useState(''),[query,setQuery]=useState(''),[results,setResults]=useState(null);
 const busyRef=useRef(false),session=useRef(0),idRef=useRef(''),uploadKey=useRef(null),fileInput=useRef(null);
 function clearWorkspace(){setReview(null);setResults(null);idRef.current='';setID('');setTitle('');setFile(null);setQuery('');uploadKey.current=null;setDirty(false);setNotice('')}
 function clearIdentity(e){session.current++;setError(message(e));setAccount(null);clearWorkspace()}
 async function loadAccount(version=session.current){setLoading(true);setAuthError('');try{const actor=await request('/api/v1/accounts/me');if(version===session.current){if(actor.role!=='teacher'){setAccount(null);goHome(actor.role);return;}setAccount(actor)}}catch(e){if(version===session.current){setAccount(null);if(e.status!==401)setAuthError(message(e))}}finally{if(version===session.current)setLoading(false)}}
 const revalidate=()=>{const version=++session.current;setAccount(null);setLoading(true);setAuthError('');setError('');setBusy(false);busyRef.current=false;clearWorkspace();void loadAccount(version)};
 useEffect(()=>{const onVisibility=()=>{if(globalThis.document?.visibilityState==='visible')revalidate()};const onPageShow=event=>{if(event.persisted)revalidate()};globalThis.document?.addEventListener('visibilitychange',onVisibility);globalThis.window?.addEventListener('pageshow',onPageShow);revalidate();return()=>{session.current++;globalThis.document?.removeEventListener('visibilitychange',onVisibility);globalThis.window?.removeEventListener('pageshow',onPageShow)}},[]);
 async function act(fn){if(busyRef.current)return;const version=session.current;busyRef.current=true;setBusy(true);setError('');setNotice('');try{await fn(version)}catch(e){if(version===session.current){setError(message(e));if(e.status===401||e.status===403)clearIdentity(e)}}finally{if(version===session.current){busyRef.current=false;setBusy(false)}}}
 async function loadReview(key,version=session.current){const data=await request(`${base}/${encodeURIComponent(key)}/review`);if(version===session.current){setReview(data);setDirty(false)}return data}
 async function upload(event){event.preventDefault();if(!file||!title.trim())return;await act(async version=>{uploadKey.current??=newIdempotencyKey();setReview(null);setDirty(false);setID('');const form=new FormData();form.append('title',title.trim());form.append('file',file);const created=await request(base,'POST',form,{'Idempotency-Key':uploadKey.current});if(version!==session.current)return;idRef.current=created.id;setID(created.id);await loadReview(created.id,version);if(version===session.current)setNotice('已上传并提取文字，请核对后审核、发布。')})}
 async function save(event){event.preventDefault();await act(async version=>{const data=await request(`${base}/${id}/review`,'PUT',{text:review.text,institution:review.institution,official_url:review.official_url,expected_version:review.version});if(version===session.current){setReview(data);setDirty(false);setNotice('审核内容已保存。')}})}
 async function publish(action){await act(async version=>{const data=await request(`${base}/${id}/${action}`,'POST',{version:review.version});if(version===session.current){setReview(data);setDirty(false);setResults(null);setNotice(action==='publish'?'资料已发布，学生可在资料检索中使用。':'资料已撤回，不再出现在检索结果中。')}})}
 function edit(field,value){setReview({...review,[field]:value});setDirty(true)}
 function pickFile(event){setFile(event.target.files?.[0]??null);uploadKey.current=null;setNotice('');setError('')}
 return h('main',{className:'teacher-documents'},
  h('header',{className:'portal-header'},h('div',null,h('p',{className:'portal-kicker'},'教师工作区'),h('h1',null,'资料入库'),h('p',null,'上传原始文件，系统自动提取文字，人工核对后发布。发布的内容会切成知识块：AI 对话会引用它，学生能在“可追溯资料检索”里查到标题与片段，但看不到原始文件与来源链接。')),h(TeacherNav,{active:'/teacher-documents'})),
  loading?h('p',{role:'status'},'正在检查登录状态…'):authError?h('section',null,h('p',{role:'alert'},authError),h('button',{onClick:revalidate},'重新检查登录')):!account?h(LoginRequired,{note:'资料上传与审核仅限教师账号；登录后本页自动加载。'}):h(React.Fragment,null,
   h(TeacherAccount,{username:account.username,role:account.role,onSignedOut:revalidate}),
   account.role==='teacher'?h('section',{'aria-label':'教师资料'},
    h('h2',null,'上传资料'),
    h('p',null,'支持 PDF、DOCX、XLSX、PNG、MD、TXT，单个文件不超过 25 MiB。DOCX 提取正文与表格文字；XLSX 按行提取首个工作表；PNG 走文字识别。CSV 暂不接收：纯文本阅读会按长度切片，表格行可能被切断，回答会串行。'),
    h('form',{onSubmit:e=>void upload(e)},
     h('label',null,'资料标题',h('input',{required:true,maxLength:200,value:title,disabled:busy,onChange:e=>setTitle(e.target.value)})),
     h('label',null,'原始文件',h('input',{ref:fileInput,type:'file',accept:'.pdf,.docx,.xlsx,.png,.md,.txt',required:true,disabled:busy,onChange:pickFile})),
     h('button',{type:'submit',disabled:busy||!file||!title.trim()},busy?'正在上传并提取…':'上传并提取文字')),
    review&&h('form',{className:'teacher-review',onSubmit:e=>void save(e)},
     h('h2',null,'核对提取内容'),
     h('p',{className:'meta'},`资料编号：${review.id} · 状态：${statusLabel[review.status]??review.status} · 第 ${review.version} 版`),
     h('label',null,'核对后的正文',h('textarea',{rows:14,required:true,value:review.text,disabled:busy,onChange:e=>edit('text',e.target.value)})),
     h('label',null,'来源院校或机构',h('input',{required:true,maxLength:160,value:review.institution,disabled:busy,onChange:e=>edit('institution',e.target.value)})),
     h('label',null,'官方来源地址（https）',h('input',{type:'url',required:true,maxLength:2048,value:review.official_url,disabled:busy,onChange:e=>edit('official_url',e.target.value)})),
     h('div',{className:'form-actions'},
      h('button',{type:'submit',disabled:busy},'保存审核'),
      h('button',{type:'button',className:'secondary-button',disabled:busy||dirty||!review.version||review.status==='published',onClick:()=>void publish('publish')},'发布'),
      h('button',{type:'button',className:'secondary-button',disabled:busy||dirty||!review.version||review.status==='withdrawn',onClick:()=>void publish('withdraw')},'撤回')),
     dirty&&h('p',{className:'meta'},'有未保存的修改，请先保存审核。')),
    h('section',{'aria-label':'读取已有资料'},
     h('h2',null,'读取已有资料'),
     h('form',{onSubmit:e=>{e.preventDefault();void act(async version=>{idRef.current=id;await loadReview(id,version)})}},
      h('label',null,'资料编号',h('input',{required:true,value:id,disabled:busy,onChange:e=>{idRef.current=e.target.value;setID(e.target.value);setReview(null);setDirty(false)}})),
      h('button',{type:'submit',disabled:busy},'读取')))
   ):h('p',null,'当前账号可检索已发布资料；上传和审核仅限教师。'),
   h('section',{'aria-label':'已发布资料'},h('h2',null,'检索已发布资料'),h('form',{onSubmit:e=>{e.preventDefault();void act(async version=>{const data=await request('/api/v1/published-documents?q='+encodeURIComponent(query));if(version===session.current)setResults(data)})}},h('label',null,'关键词',h('input',{required:true,maxLength:100,value:query,disabled:busy,onChange:e=>setQuery(e.target.value)})),h('button',{type:'submit',disabled:busy},'检索')),results&&results.length===0&&h('p',null,'没有找到已发布资料。'),results?.map(item=>h('article',{key:item.id+'-'+item.ordinal},h('h3',null,item.title),h('p',null,item.text),h('a',{href:item.official_url,rel:'noreferrer'},item.institution+' · 官方来源'))))
  ),error&&h('p',{role:'alert'},error),notice&&h('p',{role:'status'},notice));
}
