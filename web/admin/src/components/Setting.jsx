// Setting is one section of a settings page: a title and hint, then the fields.
export default function Setting({ title, hint, action, children }) {
  return (
    <section className="setting">
      <div className="setting-head">
        <div>
          <h2>{title}</h2>
          {hint && <p>{hint}</p>}
        </div>
        {action}
      </div>
      <div className="setting-body">{children}</div>
    </section>
  )
}
