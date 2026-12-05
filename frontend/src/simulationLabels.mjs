// Shared display vocabulary for the recommendation drill, used by both the
// student simulation and the read-only teacher dashboard.
export const activeStatuses=['waiting_interview','interview_sent','interview_confirmed','admission_pending'];

export const choiceStatusLabels={waiting_interview:'等待复试通知',interview_sent:'已发复试通知',interview_confirmed:'已确认参加复试',admission_pending:'等待确认待录取',interview_rejected:'已拒绝复试（可重新填报）',admission_rejected:'已拒绝待录取（可重新填报）',institution_rejected:'招生单位已拒绝（可重新填报）',withdrawn:'已撤销',admission_accepted:'已接受待录取（演练）',closed:'流程已结束'};

export const noticeStatusLabels={pending:'待确认',accepted:'已确认',rejected:'已拒绝',closed:'已结束'};

export const stageLabels={not_started:'未开始',in_progress:'填报中',admission_accepted:'已接受待录取',closed:'流程已结束'};

export function choiceIsActive(choice){return activeStatuses.includes(choice.status);}
