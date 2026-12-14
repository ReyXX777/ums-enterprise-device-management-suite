const BASE = process.env.NEXT_PUBLIC_API || "http://localhost:8080";
export async function getDevice(id: string){ const r=await fetch(`${BASE}/v1/devices/${id}`); return r.json(); }
export async function publishPolicy(policy: any){ const r=await fetch(`${BASE}/v1/policies`,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(policy)}); return r.json(); }
