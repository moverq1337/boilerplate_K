export type ActivityType = "note" | "call" | "email" | "meeting" | "system";
export type ActivityEntityType = "company" | "contact" | "deal";

export interface Activity {
  id: string;
  type: ActivityType;
  entity_type: ActivityEntityType;
  entity_id: string;
  title: string;
  body: string;
  author_id: string;
  author_name?: string;
  created_at: string;
}

export interface ActivityPayload {
  type: Exclude<ActivityType, "system">;
  entity_type: ActivityEntityType;
  entity_id: string;
  title?: string;
  body: string;
}
