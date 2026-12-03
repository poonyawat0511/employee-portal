export interface Skill {
  id: number;
  name: string;
}

export interface Profile {
  id: number;
  code: string;
  firstName: string;
  lastName: string;
  phone: string;
  email: string;
  address: string;
  photoUrl: string | null;
  skills: Skill[];
}

export interface Change {
  id: number;
  field: "phone" | "email" | "address" | "photo" | "skills";
  oldValue: unknown;
  newValue: unknown;
  changedAt: string;
}

export interface History {
  days: number;
  items: Change[];
}
