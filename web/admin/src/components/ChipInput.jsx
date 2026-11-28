import { useState } from 'react'

// ChipInput edits a list of short words, like tags or skills. Enter or comma adds one.
// suggestions are words already used elsewhere: typing one in another letter case
// reuses the existing spelling, so "Go" and "go" never become two different tags.
export default function ChipInput({ id, values, onChange, max = Infinity, placeholder, suggestions = [], className = '' }) {
  const [text, setText] = useState('')
  const same = (a, b) => a.toLowerCase() === b.toLowerCase()

  const add = () => {
    const typed = text.trim().replace(/,$/, '')
    const word = suggestions.find((s) => same(s, typed)) ?? typed
    if (word && !values.some((v) => same(v, word)) && values.length < max) onChange([...values, word])
    setText('')
  }

  const options = suggestions.filter((s) => !values.some((v) => same(v, s)))

  return (
    <div className={`tag-input ${className}`}>
      {values.map((v) => (
        <span key={v} className="chip">
          {v}
          <button type="button" aria-label={`Remove ${v}`} onClick={() => onChange(values.filter((x) => x !== v))}>×</button>
        </span>
      ))}
      {values.length < max && (
        <input
          id={id}
          value={text}
          list={options.length ? `${id}-suggestions` : undefined}
          onChange={(e) => setText(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter' || e.key === ',') {
              e.preventDefault()
              add()
            }
            if (e.key === 'Backspace' && !text && values.length) onChange(values.slice(0, -1))
          }}
          onBlur={add}
          placeholder={values.length ? '' : placeholder}
        />
      )}
      {options.length > 0 && (
        <datalist id={`${id}-suggestions`}>
          {options.map((s) => <option key={s} value={s} />)}
        </datalist>
      )}
    </div>
  )
}
