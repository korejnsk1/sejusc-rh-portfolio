import { createContext, useCallback, useContext, useEffect, useState } from "react"
import { seedEmployees } from "../data/employees"

const EmployeesContext = createContext(null)
const STORAGE_KEY = "sejusc_employees"

function readStoredEmployees() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    return raw ? JSON.parse(raw) : seedEmployees
  } catch {
    return seedEmployees
  }
}

export function EmployeesProvider({ children }) {
  const [employees, setEmployees] = useState(readStoredEmployees)

  useEffect(() => {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(employees))
  }, [employees])

  const addEmployee = useCallback((data) => {
    setEmployees((prev) => [...prev, { id: Date.now(), ...data }])
  }, [])

  return (
    <EmployeesContext.Provider value={{ employees, addEmployee }}>
      {children}
    </EmployeesContext.Provider>
  )
}

export function useEmployees() {
  const ctx = useContext(EmployeesContext)
  if (!ctx) throw new Error("useEmployees must be used within EmployeesProvider")
  return ctx
}
