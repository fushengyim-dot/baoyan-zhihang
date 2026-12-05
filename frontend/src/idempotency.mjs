// Idempotency keys must work on plain http origins, where crypto.randomUUID is absent.
export function newIdempotencyKey(){
 try{
  if(globalThis.crypto?.randomUUID)return globalThis.crypto.randomUUID();
 }catch{/* fall through to the manual key */}
 return 'k'+Date.now().toString(36)+Math.random().toString(36).slice(2)+Math.random().toString(36).slice(2);
}
