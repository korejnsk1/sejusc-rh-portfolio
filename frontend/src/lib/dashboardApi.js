import { api } from "./api"

export const dashboardApi = {
  metricas: () => api.get("/dashboard/metricas"),
}
