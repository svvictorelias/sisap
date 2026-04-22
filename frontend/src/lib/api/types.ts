export interface Keyword {
  id: number;
  value: string;
  createdAt: string;
}

export interface Match {
  id: number;
  logIndex: number;
  domain: string;
  issuer: string;
  notBefore: string;
  notAfter: string;
  matchedKeyword: string;
  observedAt: string;
}

export interface MatchesPage {
  items: Match[];
  total: number;
}

export interface Status {
  active: boolean;
  lastTreeSize?: number;
  lastCycleAt?: string;
  lastCycleProcessed: number;
  lastCycleMatched: number;
  lastError?: string;
  keywordsCount: number;
  matchesCount: number;
}

export interface ApiErrorBody {
  error: {
    code: string;
    message: string;
  };
}
