import { AuthProvider } from "@/features/auth";
import { QueryProvider } from "./providers/QueryProvider";
import { AppRouter } from "./router/AppRouter";

export function App() {
  return (
    <QueryProvider>
      <AuthProvider>
        <AppRouter />
      </AuthProvider>
    </QueryProvider>
  );
}
