import { createContext, useCallback, useContext, useEffect, useState } from "react"

const SectorsContext = createContext(null)
const STORAGE_KEY = "sejusc_sectors"
const SEED_SECTORS = ["SEDCA/UIP", "SEDCA/CIACA", "SECEX/GTI"]

function readStoredSectors() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    return raw ? JSON.parse(raw) : SEED_SECTORS
  } catch {
    return SEED_SECTORS
  }
}

export function SectorsProvider({ children }) {
  const [sectors, setSectors] = useState(readStoredSectors)

  useEffect(() => {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(sectors))
  }, [sectors])

  const addSector = useCallback((name) => {
    setSectors((prev) => [...prev, name])
  }, [])

  return <SectorsContext.Provider value={{ sectors, addSector }}>{children}</SectorsContext.Provider>
}

export function useSectors() {
  const ctx = useContext(SectorsContext)
  if (!ctx) throw new Error("useSectors must be used within SectorsProvider")
  return ctx
}
