import {TeacherNav} from './TeacherNav.mjs';
import React,{useEffect,useRef,useState} from 'react';
import {useTeacherExtraction,extractionFailure} from './useTeacherExtraction.mjs';
const h=React.createElement;
const base='/api/v1/teacher-information/documents';
async function request(path,method='GET',body,headers={},signal){
 const options={method,credentials:'same-origin',headers,signal};if(body!==undefined){options.body=body instanceof FormData?body:JSON.stringify(body);if(!(body instanceof FormData))options.headers={...headers,'Content-Type':'application/json'}}
 const response=await fetch(path,options);if(!response.ok){const error=new Error('request failed');error.status=response.status;throw error}const payload=await response.json();return payload.data;
}
const message=error=>error.status===401?'登录已失效，请重新登录。':error.status===403?'此操作仅限教师。':error.status===404?'资料不存在或不属于当前账号。':error.status===409?'资料状态已变化，请重新读取后操作。':error.status===400?'请检查文件、文字和来源地址是否符合要求。':'服务暂不可用；内容已保留，可以重试。';
export function TeacherDocuments(){
 const [account,setAccount]=useState(null),[loading,setLoading]=useState(true),[authError,setAuthError]=useState('');
 const [title,setTitle]=useState(''),[file,setFile]=useState(null),[id,setID]=useState(''),[review,setReview]=useState(null),[dirty,setDirty]=useState(false);
 const [busy,setBusy]=useState(false),[error,setError]=useState(''),[notice,setNotice]=useState(''),[query,setQuery]=useState(''),[results,setResults]=useState(null);
 const uploadKey=useRef(null),busyRef=useRef(false),session=useRef(0),idRef=useRef('');
 function clearWorkspace(){setReview(null);setResults(null);idRef.current='';setID('');setTitle('');setFile(null);setQuery('');uploadKey.current=null;setDirty(false);setNotice('');extraction.clear()}
 function clearIdentity(e){session.current++;setError(message(e));setAccount(null);clearWorkspace()}
 const extraction=useTeacherExtraction({request,message,onAuthError:clearIdentity,onReview:(data,key)=>{setID(key);setReview(data);setDirty(false);setNotice('提取完成，请核对文字后审核。')}});
 async function loadAccount(version=session.current){setLoading(true);setAuthError('');try{const actor=await request('/api/v1/accounts/me');if(version===session.current)setAccount(actor)}catch(e){if(version===session.current){setAccount(null);if(e.status!==401)setAuthError(message(e))}}finally{if(version===session.current)setLoading(false)}}
 const revalidate=()=>{const version=++session.current;setAccount(null);setLoading(true);setAuthError('');setError('');setBusy(false);busyRef.current=false;clearWorkspace();void loadAccount(version)};
 useEffect(()=>{const onVisibility=()=>{if(globalThis.document?.visibilityState==='visible')revalidate()};const onPageShow=event=>{if(event.persisted)revalidate()};globalThis.document?.addEventListener('visibilitychange',onVisibility);globalThis.window?.addEventListener('pageshow',onPageShow);revalidate();return()=>{session.current++;globalThis.document?.removeEventListener('visibilitychange',onVisibility);globalThis.window?.removeEventListener('pageshow',onPageShow);extraction.clear()}},[]);
 async function act(fn){if(busyRef.current)return;const version=session.current;busyRef.current=true;setBusy(true);setError('');setNotice('');try{await fn(version)}catch(e){if(version===session.current){setError(message(e));if(e.status===401||e.status===403)clearIdentity(e)}}finally{if(version===session.current){busyRef.current=false;setBusy(false)}}}
 async function loadReview(key=idRef.current||id,version=session.current){const data=await request(`${base}/${encodeURIComponent(key)}/review`);if(version===session.current){setReview(data);setDirty(false)}}
 async function upload(event,newTask=false){event.preventDefault();if(!file||!title.trim())return;await act(async version=>{if(newTask)uploadKey.current=null;uploadKey.current??=crypto.randomUUID();setReview(null);setDirty(false);setID('');const form=new FormData();form.append('title',title);form.append('file',file);await extraction.submit(form,uploadKey.current);if(version!==session.current)return})}
 async function save(event){event.preventDefault();await act(async version=>{const data=await request(`${base}/${id}/review`,'PUT',{text:review.text,institution:review.institution,official_url:review.official_url,expected_version:review.version});if(version===session.current){setReview(data);setDirty(false);setNotice('审核内容已保存。')}})}
 async function publish(action){await act(async version=>{const data=await request(`${base}/${id}/${action}`,'POST',{version:review.version});if(version===session.current){setReview(data);setDirty(false);setResults(null);setNotice(action==='publish'?'资料已发布，可在下方检索。':'资料已撤回，不再出现在检索结果中。')}})}
 function edit(field,value){setReview({...review,[field]:value});setDirty(true)}
 return h('main',{className:'teacher-documents'},
  h('header',null,h('h1',null,'资料管理'),h('p',{className:'muted'},'本地验收版本，请使用合成资料。提取文字须人工核对，上传不会自动发布。'),h(TeacherNav,{active:'/teacher-documents'}),h('p',{className:'muted'},'常用入口：',h('a',{href:'/positioning'},'登录与账号管理'),' · ',h('a',{href:'/knowledge'},'资料检索'),' · ',h('a',{href:'/chat'},'解题助手'),' · ',h('a',{href:'/information'},'信息检索'))),
   loading?h('p',{role:'status'},'正在检查登录状态…'):authError?h('section',null,h('p',{role:'alert'},authError),h('button',{onClick:revalidate},'重新检查登录')):!account?h('p',null,'请先登录，再返回本页。'):h(React.Fragment,null,
   h('p',null,`当前账号：${account.username}`),
   account.role==='teacher'?h('section',{'aria-label':'教师资料'},
    h('h2',null,'上传资料'),h('p',null,'支持 PNG、PDF、DOCX，文件不超过 25 MiB。DOCX 提取正文及表格文字。'),
    h('form',{onSubmit:e=>void upload(e)},h('label',null,'资料标题',h('input',{required:true,maxLength:200,value:title,disabled:busy,onChange:e=>{setTitle(e.target.value);uploadKey.current=null;extraction.clear()}})),h('label',null,'原始文件',h('input',{type:'file',accept:'.png,.pdf,.docx',required:true,disabled:busy,onChange:e=>{setFile(e.target.files?.[0]??null);uploadKey.current=null;extraction.clear()}})),h('button',{disabled:busy||extraction.waiting||!!extraction.task,type:'submit'},busy?'正在提交…':'提交提取任务')),
    h('section',{'aria-label':'提取任务'},h('h2',null,'提取任务'),
     h('form',{onSubmit:e=>{e.preventDefault();if(!busy&&!dirty)extraction.lookup()}},h('label',null,'任务编号',h('input',{value:extraction.taskID,disabled:busy||dirty,onChange:e=>{setReview(null);extraction.setTaskID(e.target.value)}})),h('button',{type:'submit',disabled:busy||dirty||extraction.polling||extraction.reading},'查询 / 继续查询')),
     !extraction.task&&!extraction.polling&&!extraction.taskError&&h('p',null,'提交文件后将在这里显示处理进度，也可以输入已有任务编号。'),
     extraction.polling&&h('p',{role:'status'},extraction.task?.status==='processing'?'正在提取文字，可以稍候…':'正在等待处理或查询任务状态…'),
     extraction.task&&h('p',null,`任务状态：${({pending:'等待处理',processing:'正在提取',succeeded:'提取完成',failed:'提取失败'})[extraction.task.status]}`),
     extraction.task?.status==='failed'&&h(React.Fragment,null,h('p',{role:'alert'},extractionFailure(extraction.task.failure_code)),h('button',{type:'button',disabled:busy||!file||!title.trim(),onClick:e=>void upload(e,true)},'重新提交提取'),!file&&h('p',null,'重新提交需要先选择原文件并填写标题。')),
     extraction.reading&&h('p',{role:'status'},'正在读取提取结果…'),
     extraction.task?.status==='succeeded'&&h('button',{type:'button',disabled:busy||dirty||extraction.reading,onClick:()=>extraction.retryReview()},'读取提取结果'),
     extraction.taskError&&h('p',{role:'alert'},extraction.taskError)),
    h('h2',null,'读取已有资料'),h('form',{onSubmit:e=>{e.preventDefault();extraction.clear();void act(()=>loadReview())}},h('label',null,'资料编号',h('input',{required:true,value:id,disabled:busy,onChange:e=>{extraction.clear();idRef.current=e.target.value;setID(e.target.value);setReview(null);setDirty(false)}})),h('button',{disabled:busy||extraction.waiting||extraction.reading,type:'submit'},'读取 / 重试')),
    review&&h('form',{onSubmit:e=>void save(e)},h('h2',null,'审核提取内容'),h('p',null,`状态：${({pending:'待审核',reviewed:'已审核',published:'已发布',withdrawn:'已撤回'})[review.status]??review.status}`),
     h('label',null,'核对后的正文',h('textarea',{rows:10,required:true,value:review.text,disabled:busy,onChange:e=>edit('text',e.target.value)})),
     h('label',null,'来源院校或机构',h('input',{required:true,maxLength:160,value:review.institution,disabled:busy,onChange:e=>edit('institution',e.target.value)})),
     h('label',null,'官方来源地址（https）',h('input',{type:'url',required:true,maxLength:2048,value:review.official_url,disabled:busy,onChange:e=>edit('official_url',e.target.value)})),
     h('button',{type:'submit',disabled:busy},'保存审核'), ' ',h('button',{type:'button',disabled:busy||dirty||!review.version||review.status==='published',onClick:()=>void publish('publish')},'发布'), ' ',h('button',{type:'button',disabled:busy||dirty||!review.version||review.status==='withdrawn',onClick:()=>void publish('withdraw')},'撤回'),dirty&&h('p',null,'有未保存的修改，请先保存审核。'))
   ):h('p',null,'当前账号可检索已发布资料；上传和审核仅限教师。'),
   h('section',{'aria-label':'已发布资料'},h('h2',null,'检索已发布资料'),h('form',{onSubmit:e=>{e.preventDefault();void act(async version=>{const data=await request('/api/v1/published-documents?q='+encodeURIComponent(query));if(version===session.current)setResults(data)})}},h('label',null,'关键词',h('input',{required:true,maxLength:100,value:query,disabled:busy,onChange:e=>setQuery(e.target.value)})),h('button',{type:'submit',disabled:busy},'检索')),results&&results.length===0&&h('p',null,'没有找到已发布资料。'),results?.map(item=>h('article',{key:item.id+'-'+item.ordinal},h('h3',null,item.title),h('p',null,item.text),h('a',{href:item.official_url,rel:'noreferrer'},item.institution+' · 官方来源'))))
  ),error&&h('p',{role:'alert'},error),notice&&h('p',{role:'status'},notice));
}
