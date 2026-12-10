import { apiPost } from "./api";

export async function powerServer(id: string, action: "start" | "stop" | "restart" | "kill") {
  return apiPost<{ status: string }>(`/api/servers/${id}/power`, { action });
}
