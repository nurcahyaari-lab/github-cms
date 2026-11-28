// EntryActions moves or removes one item of a list. update gets a draft copy to change.
export default function EntryActions({ list, i, length, update }) {
  const move = (to) => update((d) => d[list].splice(to, 0, d[list].splice(i, 1)[0]))
  return (
    <div className="entry-actions">
      <button type="button" className="text-button" disabled={i === 0} onClick={() => move(i - 1)}>Move up</button>
      <button type="button" className="text-button" disabled={i === length - 1} onClick={() => move(i + 1)}>Move down</button>
      <button type="button" className="text-button danger-text" onClick={() => update((d) => d[list].splice(i, 1))}>Remove</button>
    </div>
  )
}
