// countTags returns [tag, count] pairs for a list of posts, most used first.
// Tags that differ only in letter case count as one.
export function countTags(posts) {
  const counts = new Map()
  for (const post of posts ?? []) {
    for (const tag of post.tags ?? []) {
      const key = [...counts.keys()].find((k) => k.toLowerCase() === tag.toLowerCase()) ?? tag
      counts.set(key, (counts.get(key) ?? 0) + 1)
    }
  }
  return [...counts].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))
}

// hasTag reports if a post has the tag, ignoring letter case.
export const hasTag = (post, tag) => (post.tags ?? []).some((t) => t.toLowerCase() === tag.toLowerCase())
