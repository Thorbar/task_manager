export type Status = 'pending' | 'completed';

export interface TaskInput {
  title: string;
  description: string;
  status: Status;
}

export interface Task extends TaskInput {
  id: number;
  user_id: number;
  username: string;
  created_at: string;
}

export interface User {
  username: string;
  email: string;
  name: string;
  surname: string;
  created_at: string;
}
