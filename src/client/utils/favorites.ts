import { createResource } from 'solid-js';
import { api } from '../services/api';
import type { Favorite } from '../types';
import { fromAppPath } from './path';

// Favorite existence status (plan.md §19). Missing favorites are kept in the
// database and surfaced as greyed-out "Missing" rows that refuse navigation —
// never silently deleted. Each favorite path is stat'd once (per mounted row)
// through the read-only fsStat endpoint.

export interface FavoriteStatus {
  logical: () => string;
  exists: () => boolean;
  missing: () => boolean;
  loading: () => boolean;
}

export function createFavoriteStatus(fav: () => Favorite): FavoriteStatus {
  const logical = () => fromAppPath(fav().path);
  const [data] = createResource(logical, (p) => api.fsStat(p));
  return {
    logical,
    exists: () => data() !== undefined && data.error === undefined,
    missing: () => !data.loading && data.error !== undefined,
    loading: () => data.loading,
  };
}
