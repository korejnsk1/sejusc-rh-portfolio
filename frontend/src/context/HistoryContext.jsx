import { createContext, useCallback, useContext, useEffect, useState } from "react"
import { seedHistory } from "../data/history"

const HistoryContext = createContext(null)
const STORAGE_KEY = "sejusc_history"

function readStoredHistory() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    return raw ? JSON.parse(raw) : seedHistory
  } catch {
    return seedHistory
  }
}

export function HistoryProvider({ children }) {
  const [events, setEvents] = useState(readStoredHistory)

  useEffect(() => {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(events))
  }, [events])

  const logEvent = useCallback((event) => {
    setEvents((prev) => [{ id: Date.now(), timestamp: new Date().toISOString(), ...event }, ...prev])
  }, [])

  return <HistoryContext.Provider value={{ events, logEvent }}>{children}</HistoryContext.Provider>
}

export function useHistory() {
  const ctx = useContext(HistoryContext)
  if (!ctx) throw new Error("useHistory must be used within HistoryProvider")
  return ctx
}
