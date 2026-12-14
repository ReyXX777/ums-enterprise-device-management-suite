"use client";
import { useState } from "react";
export default function Home(){
  const [deviceId,setDeviceId]=useState("dev-001");
  const [result,setResult]=useState("");
  async function publish(){
    const r=await fetch("http://localhost:8080/v1/policies",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({policyId:"pol-001",version:"v2.4",schemaVersion:2,configPayload:{kiosk:{mode:"single",allowedApps:["com.ums.pos"]}},signature:""})});
    setResult(await r.text());
  }
  async function check(){
    const r=await fetch(`http://localhost:8080/v1/devices/${deviceId}`); setResult(await r.text());
  }
  return (<main style={{fontFamily:"system-ui",padding:32,maxWidth:720}}>
    <h1>UMS-MDM — Fleet Console</h1><p>Publish Policy v2.4 -> reconciler -> cmd-901 seq 14 -> ACK -> COMPLIANT.</p>
    <input value={deviceId} onChange={e=>setDeviceId(e.target.value)} style={{padding:8,marginRight:8}} />
    <button onClick={publish} style={{padding:"8px 16px",marginRight:8}}>Publish Policy v2.4</button>
    <button onClick={check} style={{padding:"8px 16px"}}>Check Device</button>
    <pre style={{background:"#111",color:"#0f0",padding:16,marginTop:16,whiteSpace:"pre-wrap"}}>{result}</pre>
    <p>RBAC: role-scoped fleet view. Rollout: staged % + rollback in control-plane config.</p>
  </main>);
}
