// ── Enums ─────────────────────────────────────────────────────────────────────

export type ProjectStatus = 'active' | 'on_hold' | 'completed' | 'archived'
export type EpicStatus = 'not_started' | 'in_progress' | 'completed' | 'failed'
export type FeatureStatus = 'planned' | 'in_progress' | 'completed' | 'blocked' | 'deferred'
export type FeatureType = 'feature' | 'phase'
export type TaskStatus = 'not_started' | 'in_progress' | 'completed' | 'failed'
export type BacklogStatus = 'open' | 'in_review' | 'accepted' | 'rejected' | 'promoted'
export type BacklogPriority = 'low' | 'medium' | 'high' | 'critical'
export type DecisionStatus = 'open' | 'decided' | 'deferred' | 'superseded'
export type GapStatus = 'open' | 'acknowledged' | 'resolved'
export type GapKind = 'scope' | 'technical' | 'resource' | 'risk' | 'dependency' | 'other'
export type GapPriority = 'low' | 'medium' | 'high' | 'critical'
export type DependencyKind = 'blocks' | 'relates_to'
export type DocumentType = 'general' | 'architecture' | 'api' | 'runbook' | 'retrospective'

// ── Response envelope ─────────────────────────────────────────────────────────

export interface ApiResponse<T> {
  data: T
  error: null
}

export interface ApiError {
  code: string
  message: string
}

export interface ApiErrorResponse {
  data: null
  error: ApiError
}

// ── Domain types ──────────────────────────────────────────────────────────────

export interface Project {
  id: string
  name: string
  description: string
  status: ProjectStatus
  working_branch: string | null
  dod: string
  dor: string
  created_at: string
  updated_at: string
}

export interface ProjectGoal {
  id: string
  project_id: string
  description: string
  achieved: boolean
  order_index: number
  created_at: string
  updated_at: string
}

export interface TechStackEntry {
  id: string
  project_id: string
  concern: string
  choice: string
  rationale: string
  order_index: number
  created_at: string
  updated_at: string
}

export interface Decision {
  id: string
  project_id: string
  title: string
  description: string
  status: DecisionStatus
  outcome: string | null
  rationale: string | null
  created_at: string
  updated_at: string
}

export interface Epic {
  id: string
  project_id: string
  name: string
  description: string
  status: EpicStatus
  order_index: number
  created_at: string
  updated_at: string
}

export interface Feature {
  id: string
  project_id: string
  epic_id: string | null
  name: string
  description: string
  type: FeatureType
  status: FeatureStatus
  branch_name: string | null
  base_branch: string | null
  commit_hash: string | null
  success_criteria: string
  testing_criteria: string
  notes: string
  order_index: number
  created_at: string
  updated_at: string
}

export interface Task {
  id: string
  feature_id: string
  user_story_id: string | null
  name: string
  description: string
  testing_criteria: string
  status: TaskStatus
  order_index: number
  created_at: string
  updated_at: string
}

export interface UserStory {
  id: string
  feature_id: string
  title: string
  description: string
  acceptance_criteria: string
  order_index: number
  created_at: string
  updated_at: string
}

export interface BacklogItem {
  id: string
  project_id: string
  feature_id: string | null
  title: string
  description: string
  type: FeatureType
  priority: BacklogPriority
  status: BacklogStatus
  source: string
  order_index: number
  created_at: string
  updated_at: string
}

export interface Document {
  id: string
  project_id: string
  type: DocumentType
  title: string
  content: string
  created_at: string
  updated_at: string
}

export interface Gap {
  id: string
  project_id: string
  feature_id: string | null
  title: string
  description: string
  kind: GapKind
  priority: GapPriority
  status: GapStatus
  source: string
  created_at: string
  updated_at: string
}

// ── Dependency graph ──────────────────────────────────────────────────────────

export interface FeatureDependency {
  from_feature_id: string
  to_feature_id: string
  kind: DependencyKind
}

export interface GraphNode {
  id: string
  feature: Feature
  in_degree: number
  out_degree: number
  coupling_score: number
}

export interface GraphEdge {
  from_feature_id: string
  to_feature_id: string
  kind: DependencyKind
}

export interface GraphResponse {
  nodes: GraphNode[]
  edges: GraphEdge[]
}

export interface GraphOrderResponse {
  order: string[]
  has_cycle: boolean
}

export interface IndependentSet {
  ids: string[]
}

export interface ComplexityReport {
  feature_id: string
  in_degree: number
  out_degree: number
  coupling_score: number
  blockers: string[]
  blocks: string[]
}

// ── Roadmap ───────────────────────────────────────────────────────────────────

export interface RoadmapFeature {
  feature: Feature
  tasks_total: number
  tasks_completed: number
}

export interface RoadmapEpic {
  epic: Epic
  features: RoadmapFeature[]
}

export interface RoadmapView {
  project: Project
  epics: RoadmapEpic[]
  unepiced_features: RoadmapFeature[]
}

// ── Task search ───────────────────────────────────────────────────────────────

export interface TaskSearchResult {
  task: Task
  feature: Feature
  project: Project
}
