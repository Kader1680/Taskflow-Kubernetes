"use client";
import { FormEvent, useEffect, useState } from "react";
type Task = { id:number; title:string; completed:boolean; created_at:string };
const API = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";
export default function Home() {
  const [tasks,setTasks]=useState<Task[]>([]);
  const [title,setTitle]=useState("");
  const [error,setError]=useState("");
  const [loading,setLoading]=useState(true);
  async function load(){try{const r=await fetch(`${API}/api/tasks`);if(!r.ok)throw new Error("Could not load tasks");setTasks(await r.json());setError("")}catch(e){setError(e instanceof Error?e.message:"API unavailable")}finally{setLoading(false)}}
  useEffect(()=>{void load()},[]);
  async function create(e:FormEvent){e.preventDefault();if(!title.trim())return;try{const r=await fetch(`${API}/api/tasks`,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({title})});if(!r.ok)throw new Error("Could not create task");setTitle("");await load()}catch(e){setError(e instanceof Error?e.message:"Request failed")}}
  async function toggle(t:Task){try{const r=await fetch(`${API}/api/tasks/${t.id}`,{method:"PATCH",headers:{"Content-Type":"application/json"},body:JSON.stringify({completed:!t.completed})});if(!r.ok)throw new Error("Update failed");await load()}catch(e){setError(e instanceof Error?e.message:"Request failed")}}
  async function remove(id:number){try{const r=await fetch(`${API}/api/tasks/${id}`,{method:"DELETE"});if(!r.ok)throw new Error("Delete failed");await load()}catch(e){setError(e instanceof Error?e.message:"Request failed")}}
  return <main><div className="top"><div><h1>TaskFlow</h1><div className="muted">A tiny app for your Kubernetes journey.</div></div><span className="status">API client</span></div>
    <section className="panel"><h2>Your tasks</h2><p className="muted">Create a task, complete it, or remove it.</p>
      <form onSubmit={create}><input value={title} onChange={e=>setTitle(e.target.value)} placeholder="e.g. Deploy backend to Kubernetes" aria-label="Task title"/><button disabled={!title.trim()}>Add task</button></form>
      {error&&<p className="error">{error}. Check that the backend is reachable.</p>}
      {loading?<p className="muted">Loading…</p>:tasks.length===0?<p className="muted">No tasks yet. Add your first one.</p>:<ul>{tasks.map(t=><li className="task" key={t.id}><input type="checkbox" checked={t.completed} onChange={()=>void toggle(t)} aria-label="Complete task" style={{flex:"none",width:18}}/><span className={t.completed?"done":""}>{t.title}</span><button className="delete" onClick={()=>void remove(t.id)}>Delete</button></li>)}</ul>}
    </section><p className="muted" style={{marginTop:18,fontSize:13}}>Learning goal: deploy this application, then operate it with Kubernetes.</p></main>;
}
