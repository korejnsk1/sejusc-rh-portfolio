import { createContext, useCallback, useContext, useEffect, useState } from "react"
import { seedHolidays } from "../data/holidays"

const HolidaysContext = createContext(null)
const STORAGE_KEY = "sejusc_holidays"

function readStoredHolidays() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    return raw ? JSON.parse(raw) : seedHolidays
  } catch {
    return seedHolidays
  }
}

export function HolidaysProvider({ children }) {
  const [holidays, setHolidays] = useState(readStoredHolidays)

  useEffect(() => {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(holidays))
  }, [holidays])

  const upsertHoliday = useCallback((date, data) => {
    setHolidays((prev) => ({ ...prev, [date]: data }))
  }, [])

  const removeHoliday = useCallback((date) => {
    setHolidays((prev) => {
      const next = { ...prev }
      delete next[date]
      return next
    })
  }, [])

  return (
    <HolidaysContext.Provider value={{ holidays, upsertHoliday, removeHoliday }}>
      {children}
    </HolidaysContext.Provider>
  )
}

export function useHolidays() {
  const ctx = useContext(HolidaysContext)
  if (!ctx) throw new Error("useHolidays must be used within HolidaysProvider")
  return ctx
}
