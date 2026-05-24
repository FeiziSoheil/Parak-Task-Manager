import { redirect } from "next/navigation";
import { ROUTES } from "@/constants/routes";

/** Root redirect — middleware also handles this; kept as fallback for SSR */
export default function HomePage() {
  redirect(ROUTES.login);
}
