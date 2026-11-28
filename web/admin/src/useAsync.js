import { useCallback, useEffect, useState } from 'react'

// useAsync runs fn on mount and when deps change. reload runs it again.
export function useAsync(fn, deps = []) {
  const [state, setState] = useState({ loading: true })
  // eslint-disable-next-line react-hooks/exhaustive-deps
  const run = useCallback(fn, deps)

  const reload = useCallback(() => {
    setState((s) => ({ ...s, loading: true, error: null }))
    return run()
      .then((data) => setState({ data }))
      .catch((error) => setState({ error }))
  }, [run])

  useEffect(() => {
    reload()
  }, [reload])

  return { ...state, reload, setData: (data) => setState({ data }) }
}
