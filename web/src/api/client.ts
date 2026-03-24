import type { GenerateResponse, Project, Skill } from '../types'

const BASE = '/api/v1'

export async function generateProject(requirement: string): Promise<GenerateResponse> {
  const response = await fetch(`${BASE}/generate`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ requirement }),
  })
  if (!response.ok) {
    throw new Error(`Generate failed: ${response.status} ${response.statusText}`)
  }
  return response.json() as Promise<GenerateResponse>
}

export async function getProject(id: string): Promise<Project> {
  const response = await fetch(`${BASE}/projects/${id}`)
  if (!response.ok) {
    throw new Error(`Get project failed: ${response.status} ${response.statusText}`)
  }
  return response.json() as Promise<Project>
}

export async function getSkills(): Promise<Skill[]> {
  const response = await fetch(`${BASE}/skills`)
  if (!response.ok) {
    throw new Error(`Get skills failed: ${response.status} ${response.statusText}`)
  }
  return response.json() as Promise<Skill[]>
}

export function getExportUrl(id: string): string {
  return `${BASE}/projects/${id}/export`
}
