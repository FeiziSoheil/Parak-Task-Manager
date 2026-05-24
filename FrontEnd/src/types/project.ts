export interface ProjectMember {
  id: string;
  full_name: string;
  email: string;
}

export interface Project {
  id: string;
  title: string;
  description: string;
  created_by: string;
  members: ProjectMember[];
  created_at: string;
  updated_at: string;
}
