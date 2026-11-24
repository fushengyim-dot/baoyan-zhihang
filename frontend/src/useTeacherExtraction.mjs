import {useEffect,useRef,useState} from 'react';
export const extractionBase='/api/v1/teacher-information/extraction-tasks';
const uuid=/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;
export function validExtractionTask(value,expected){
 if(!value||!uuid.test(value.id)||expected&&value.id!==expected||!['pending','processing','succeeded','failed'].includes(value.status)||!Number.isInteger(value.attempts)||value.attempts<0||value.attempts>5)return false;
 return value.status==='succeeded'?value.document_id===value.id:!value.document_id;
}
export const extractionFailure=code=>({authorization_revoked:'教师权限已变化，请重新登录确认。',original_integrity:'原件校验未通过，请重新选择文件。',original_unavailable:'暂时无法读取原件，请稍后重新提交。',invalid_metadata:'资料信息不完整，请检查后重新提交。',invalid_extraction:'未能提取有效文字，请检查文件内容。',attempts_exhausted:'多次处理仍未成功，请稍后重新提交。',extraction_failed:'文件提取失败，请检查文件后重新提交。'})[code]??'文件提取失败，请检查文件后重新提交。';

export function useTeacherExtraction(options){
 const callbacks=useRef(options);callbacks.current=options;
 const [task,setTask]=useState(null),[taskID,setTaskID]=useState(''),[taskError,setTaskError]=useState(''),[polling,setPolling]=useState(false),[reading,setReading]=useState(false);
 const epoch=useRef(0),timer=useRef(null),controller=useRef(null),alive=useRef(true),current=useRef(null);
 function stop(){epoch.current++;clearTimeout(timer.current);controller.current?.abort();controller.current=null;}
 function clear(){stop();current.current=null;setTask(null);setTaskID('');setTaskError('');setPolling(false);setReading(false);}
 useEffect(()=>{alive.current=true;return()=>{alive.current=false;stop()}},[]);
 const fresh=token=>alive.current&&token===epoch.current;
 async function call(path,method,body,headers,token){
  const c=new AbortController();controller.current=c;const timeout=setTimeout(()=>c.abort(),method==='POST'?30000:10000);
  try{return await callbacks.current.request(path,method,body,headers,c.signal)}finally{clearTimeout(timeout);if(controller.current===c)controller.current=null;}
 }
 function fail(error,token){if(!fresh(token))return;setPolling(false);setReading(false);setTaskError(error.status===404?'未找到任务，或提取服务尚未启用。请确认账号和任务编号。':callbacks.current.message(error));if(error.status===401||error.status===403){clear();callbacks.current.onAuthError(error);}}
 async function openReview(value,token){
  setPolling(false);setReading(true);
  try{const data=await call(`/api/v1/teacher-information/documents/${value.document_id}/review`,'GET',undefined,{},token);if(fresh(token)){callbacks.current.onReview(data,value.document_id);setReading(false);}}
  catch(error){fail(error,token)}
 }
 function apply(value,token,count){
  if(!fresh(token))return;
  if(!validExtractionTask(value,current.current?.id))throw new Error('invalid task response');
  current.current=value;setTask(value);setTaskID(value.id);setTaskError('');
  if(value.status==='succeeded'){void openReview(value,token);return}
  if(value.status==='failed'){setPolling(false);return}
  if(count>=60){setPolling(false);setTaskError('处理仍未结束，已暂停自动查询。可以继续查询，不必重复上传。');return}
  setPolling(true);timer.current=setTimeout(()=>void poll(value.id,token,count+1),2000);
 }
 async function poll(id,token,count){try{const data=await call(`${extractionBase}/${id}`,'GET',undefined,{},token);if(fresh(token)){if(!validExtractionTask(data,id))throw new Error('invalid task response');apply(data,token,count)}}catch(error){fail(error,token)}}
 async function submit(form,key){
  stop();current.current=null;setTask(null);setTaskError('');setPolling(false);const token=epoch.current;
  try{const data=await call(extractionBase,'POST',form,{'Idempotency-Key':key},token);if(fresh(token))apply(data,token,0)}catch(error){fail(error,token)}
 }
 function lookup(){const id=taskID.trim();stop();setTaskError('');setReading(false);setPolling(false);current.current=null;setTask(null);if(!uuid.test(id)){setTaskError('请输入完整的任务编号。');return}current.current={id};setPolling(true);void poll(id,epoch.current,0)}
 function retryReview(){const value=current.current;if(value?.status!=='succeeded')return;stop();setTaskError('');void openReview(value,epoch.current)}
 return {task,taskID,setTaskID:value=>{clear();setTaskID(value)},taskError,polling,reading,clear,submit,lookup,retryReview,waiting:task?.status==='pending'||task?.status==='processing'};
}
