import { gitConfig } from "./shared";

export interface GitHubReleaseMeta {
  tagName: string;
  immutable?: boolean;
  commitSha?: string;
  tagVerified?: boolean;
  commitVerified?: boolean;
  runUrl?: string;
  attestationUrl?: string;
}

const API_HEADERS: Record<string, string> = {
  Accept: "application/vnd.github+json",
  "User-Agent": "EnvLock-Website",
  "X-GitHub-Api-Version": "2026-03-10",
};

const GRAPHQL_QUERY = `
  query($owner: String!, $repo: String!) {
    repository(owner: $owner, name: $repo) {
      releases(first: 100, orderBy: { field: CREATED_AT, direction: DESC }) {
        nodes {
          tagName
          immutable
          tag {
            target {
              __typename
              ... on Tag {
                oid
                target {
                  ... on Commit {
                    oid
                    signature {
                      isValid
                    }
                  }
                }
              }
              ... on Commit {
                oid
                signature {
                  isValid
                }
              }
            }
          }
        }
      }
    }
  }
`;

interface GraphQLTargetCommit {
  __typename?: "Commit";
  oid?: string;
  signature?: { isValid?: boolean } | null;
}

interface GraphQLTargetTag {
  __typename?: "Tag";
  oid?: string;
  target?: { oid?: string; signature?: { isValid?: boolean } | null } | null;
}

interface GraphQLResponse {
  data?: {
    repository?: {
      releases?: {
        nodes?: Array<{
          tagName?: string;
          immutable?: boolean;
          tag?: {
            target?: GraphQLTargetTag | GraphQLTargetCommit | null;
          } | null;
        }>;
      };
    };
  };
  errors?: Array<{ message?: string }>;
}

async function fetchGitHubRest(url: string, token?: string): Promise<Response> {
  const headers: Record<string, string> = token
    ? { ...API_HEADERS, Authorization: `Bearer ${token}` }
    : API_HEADERS;
  const res = await fetch(url, {
    headers,
    signal: AbortSignal.timeout(8000),
  });
  if (token && res.status === 401) {
    console.warn("GITHUB_TOKEN rejected (401); retrying REST unauthenticated.");
    return fetch(url, {
      headers: API_HEADERS,
      signal: AbortSignal.timeout(8000),
    });
  }
  return res;
}

async function fetchViaGraphQL(token: string): Promise<{
  map: Map<string, GitHubReleaseMeta> | null;
  unauthorized: boolean;
}> {
  const res = await fetch("https://api.github.com/graphql", {
    method: "POST",
    headers: {
      ...API_HEADERS,
      Authorization: `Bearer ${token}`,
      "Content-Type": "application/json",
    },
    body: JSON.stringify({
      query: GRAPHQL_QUERY,
      variables: { owner: gitConfig.user, repo: gitConfig.repo },
    }),
    signal: AbortSignal.timeout(8000),
  });

  if (res.status === 401) {
    console.warn("GITHUB_TOKEN rejected (401); falling back to public REST.");
    return { map: null, unauthorized: true };
  }
  if (!res.ok) return { map: null, unauthorized: false };

  const json = (await res.json()) as GraphQLResponse;
  if (json.errors?.length || !json.data?.repository?.releases?.nodes) {
    if (json.errors?.length) {
      console.warn("GitHub GraphQL release query errors:", json.errors);
    }
    return { map: null, unauthorized: false };
  }

  const map = new Map<string, GitHubReleaseMeta>();
  const annotatedTags: Array<{ tagName: string; tagOid: string }> = [];

  for (const node of json.data.repository.releases.nodes) {
    if (!node.tagName) continue;

    const target = node.tag?.target;
    let commitSha: string | undefined;
    let commitVerified: boolean | undefined;

    if (target?.__typename === "Tag") {
      commitSha = target.target?.oid;
      commitVerified = target.target?.signature?.isValid === true;
      if (target.oid) {
        annotatedTags.push({ tagName: node.tagName, tagOid: target.oid });
      }
    } else if (target?.__typename === "Commit") {
      commitSha = target.oid;
      commitVerified = target.signature?.isValid === true;
    }

    map.set(node.tagName, {
      tagName: node.tagName,
      immutable: node.immutable,
      commitSha,
      commitVerified,
    });
  }

  // GraphQL's Tag type has no signature field, so verify annotated tags via REST.
  const base = `https://api.github.com/repos/${gitConfig.user}/${gitConfig.repo}`;
  await Promise.all(
    annotatedTags.map(async ({ tagName, tagOid }) => {
      try {
        const tagRes = await fetch(`${base}/git/tags/${tagOid}`, {
          headers: { ...API_HEADERS, Authorization: `Bearer ${token}` },
          signal: AbortSignal.timeout(8000),
        });
        if (!tagRes.ok) return;
        const tagJson = (await tagRes.json()) as {
          verification?: { verified?: boolean };
        };
        const entry = map.get(tagName);
        if (entry) {
          entry.tagVerified = tagJson.verification?.verified === true;
        }
      } catch {}
    })
  );

  return { map, unauthorized: false };
}

async function fetchViaRest(
  token?: string
): Promise<Map<string, GitHubReleaseMeta>> {
  const base = `https://api.github.com/repos/${gitConfig.user}/${gitConfig.repo}`;

  const [releasesRes, tagsRes] = await Promise.all([
    fetchGitHubRest(`${base}/releases?per_page=100`, token),
    fetchGitHubRest(`${base}/tags?per_page=100`, token),
  ]);

  const map = new Map<string, GitHubReleaseMeta>();

  if (releasesRes.ok) {
    const releases = (await releasesRes.json()) as Array<{
      tag_name?: string;
      immutable?: boolean;
    }>;
    for (const rel of releases) {
      if (!rel.tag_name) continue;
      map.set(rel.tag_name, {
        tagName: rel.tag_name,
        immutable: rel.immutable,
      });
    }
  }

  if (tagsRes.ok) {
    const tags = (await tagsRes.json()) as Array<{
      name?: string;
      commit?: { sha?: string };
    }>;
    for (const tag of tags) {
      if (!tag.name || !tag.commit?.sha) continue;
      const existing = map.get(tag.name) ?? { tagName: tag.name };
      existing.commitSha = tag.commit.sha;
      map.set(tag.name, existing);
    }
  }

  return map;
}

async function fetchReleaseRunUrls(
  token?: string
): Promise<Map<string, string>> {
  const url = `https://api.github.com/repos/${gitConfig.user}/${gitConfig.repo}/actions/workflows/release.yml/runs?per_page=100&status=success`;
  const map = new Map<string, string>();

  try {
    const res = await fetchGitHubRest(url, token);
    if (!res.ok) return map;

    const json = (await res.json()) as {
      workflow_runs?: Array<{ head_branch?: string; html_url?: string }>;
    };
    for (const run of json.workflow_runs ?? []) {
      if (run.head_branch && run.html_url && !map.has(run.head_branch)) {
        map.set(run.head_branch, run.html_url);
      }
    }
  } catch {}

  return map;
}

async function fetchAttestationUrlsByRunId(): Promise<Map<string, string>> {
  const repoBase = `https://github.com/${gitConfig.user}/${gitConfig.repo}`;
  const map = new Map<string, string>();

  try {
    // GitHub's REST API only exposes per-asset blob IDs, not the UI attestation ID.
    const listRes = await fetch(`${repoBase}/attestations`, {
      headers: { "User-Agent": "EnvLock-Website" },
      signal: AbortSignal.timeout(8000),
    });
    if (!listRes.ok) return map;

    const listHtml = await listRes.text();
    const ids = [
      ...new Set(
        [...listHtml.matchAll(/\/attestations\/(\d+)/g)].map((m) => m[1])
      ),
    ];

    await Promise.all(
      ids.map(async (id) => {
        try {
          const url = `${repoBase}/attestations/${id}`;
          const res = await fetch(url, {
            headers: { "User-Agent": "EnvLock-Website" },
            signal: AbortSignal.timeout(8000),
          });
          if (!res.ok) return;
          const html = await res.text();
          const runMatch = html.match(/\/actions\/runs\/(\d+)/);
          if (runMatch && !map.has(runMatch[1])) {
            map.set(runMatch[1], url);
          }
        } catch {}
      })
    );
  } catch {}

  return map;
}

export async function getGitHubReleaseMeta(): Promise<
  Map<string, GitHubReleaseMeta>
> {
  const token = process.env.GITHUB_TOKEN || process.env.GH_TOKEN;

  try {
    const runUrlsPromise = fetchReleaseRunUrls(token);
    const attestationsPromise = fetchAttestationUrlsByRunId();
    let map: Map<string, GitHubReleaseMeta> | null = null;
    let restToken = token;

    if (token) {
      const gql = await fetchViaGraphQL(token);
      map = gql.map;
      if (gql.unauthorized) restToken = undefined;
    }
    if (!map || map.size === 0) {
      map = await fetchViaRest(restToken);
    }

    const [runUrls, attestationUrls] = await Promise.all([
      runUrlsPromise,
      attestationsPromise,
    ]);
    for (const [tagName, runUrl] of runUrls) {
      const existing = map.get(tagName) ?? { tagName };
      existing.runUrl = runUrl;
      const runId = runUrl.match(/\/actions\/runs\/(\d+)/)?.[1];
      if (runId && attestationUrls.has(runId)) {
        existing.attestationUrl = attestationUrls.get(runId);
      }
      map.set(tagName, existing);
    }

    return map;
  } catch (err) {
    console.warn(
      "Could not fetch GitHub release metadata; rendering changelog without it.",
      err
    );
    return new Map();
  }
}
