export interface PageResult<T> {
  items: T[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

export interface ApiEnvelope<T> {
  data: T;
}

export interface ApiErrorPayload {
  error?: {
    code: string;
    message: string;
  };
}

export interface AuthTokens {
  access_token: string;
  refresh_token: string;
  expires_in: number;
}
