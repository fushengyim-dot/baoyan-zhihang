// The mock system runs on a virtual 2027 recommendation timeline: real
// timestamps still drive the 48-hour locks, but every displayed date is mapped
// onto the official filing window so the drill feels like the real season.
const scenarioOffset=Date.parse('2026-09-21T01:00:00Z')-Date.parse('2026-12-05T02:00:00Z');
const dayFormatter=new Intl.DateTimeFormat('zh-CN',{timeZone:'Asia/Shanghai',year:'numeric',month:'numeric',day:'numeric'});
const clockFormatter=new Intl.DateTimeFormat('zh-CN',{timeZone:'Asia/Shanghai',hour:'2-digit',minute:'2-digit',second:'2-digit',hourCycle:'h23'});

export function scenarioTime(value,kind='choice'){
 const timestamp=new Date(value).getTime();
 if(!Number.isFinite(timestamp))return '暂无情境时间';
 const shifted=new Date(timestamp+scenarioOffset);
 const date=kind==='interview'?'2026/9/22':kind==='admission'?'2026/9/24':dayFormatter.format(shifted);
 const parts=Object.fromEntries(clockFormatter.formatToParts(shifted).filter(part=>part.type!=='literal').map(part=>[part.type,part.value]));
 const hour=Math.max(kind==='admission'?14:kind==='interview'?8:0,Number(parts.hour));
 return `${date} ${String(hour).padStart(2,'0')}:${parts.minute}:${parts.second}`;
}

export function messageScenarioKind(text){
 if(text.includes('待录取'))return 'admission';
 if(text.includes('复试'))return 'interview';
 return 'choice';
}
