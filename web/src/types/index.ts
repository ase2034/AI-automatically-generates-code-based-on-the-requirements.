export interface Project {
  id: string
  requirement: string
  status: 'pending' | 'generating' | 'completed' | 'failed'
  files: ProjectFile[]
  created_at: string
  updated_at?: string
}

export interface ProjectFile {
  id: number
  filepath: string
  content: string
  file_type: string
}

export interface StepEvent {
  step_name: string
  event_type: 'start' | 'complete' | 'error' | 'retry'
  payload?: string
}

export interface Skill {
  name: string
  trigger: string
  rules: SkillRule[]
}

export interface SkillRule {
  id: string
  severity: 'error' | 'warn'
  description: string
  value?: number
}

export interface GenerateResponse {
  project_id: string
  status: 'pending' | 'generating'
}
