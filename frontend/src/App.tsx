import { BrowserRouter, Routes, Route, Navigate } from "react-router-dom";
import { AuthProvider, useAuth } from "@/contexts/AuthContext";
import DashboardLayout from "@/layouts/DashboardLayout";
import { RequireRole } from "@/components/auth/RequireRole";
import {
  LoginPage,
  DashboardPage,
  StudentListPage,
  SettingsPage,
  EnrollStudentPage,
  GradeEntryPage,
  InvoicesPage,
  SubjectsPage,
  PromotionsPage,
  TuitionsPage,
  DiscountsPage,
  HireEmployeePage,
} from "@/pages";

// =============================================================================
// Protected Route Wrapper
// Redirects unauthenticated users to /login.
// =============================================================================

function ProtectedRoute({ children }: { children: React.ReactNode }) {
  const { isAuthenticated, isLoading } = useAuth();

  if (isLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-gray-50">
        <div className="text-center space-y-4 animate-fade-in">
          <div className="spinner spinner-dark w-10 h-10 mx-auto" />
          <p className="text-sm text-gray-500 font-medium">جاري التحميل...</p>
        </div>
      </div>
    );
  }

  if (!isAuthenticated) {
    return <Navigate to="/login" replace />;
  }

  return <>{children}</>;
}

// =============================================================================
// App — Root Component
// =============================================================================

function AppRoutes() {
  return (
    <Routes>
      {/* Public Route */}
      <Route path="/login" element={<LoginPage />} />

      {/* Protected Routes — wrapped in DashboardLayout */}
      <Route
        path="/"
        element={
          <ProtectedRoute>
            <DashboardLayout />
          </ProtectedRoute>
        }
      >
        <Route index element={<DashboardPage />} />
        <Route path="students" element={<StudentListPage />} />
        <Route path="settings" element={<SettingsPage />} />

        <Route
          path="enrollment"
          element={
            <RequireRole allow={["super_admin", "accountant"]}>
              <EnrollStudentPage />
            </RequireRole>
          }
        />

        <Route
          path="academic/grades"
          element={
            <RequireRole allow={["super_admin", "professor"]}>
              <GradeEntryPage />
            </RequireRole>
          }
        />
        <Route
          path="academic/subjects"
          element={
            <RequireRole allow={["super_admin", "professor"]}>
              <SubjectsPage />
            </RequireRole>
          }
        />
        <Route
          path="academic/promotions"
          element={
            <RequireRole allow={["super_admin"]}>
              <PromotionsPage />
            </RequireRole>
          }
        />

        <Route
          path="financial/invoices"
          element={
            <RequireRole allow={["super_admin", "accountant"]}>
              <InvoicesPage />
            </RequireRole>
          }
        />
        <Route
          path="financial/tuitions"
          element={
            <RequireRole allow={["super_admin", "accountant"]}>
              <TuitionsPage />
            </RequireRole>
          }
        />
        <Route
          path="financial/discounts"
          element={
            <RequireRole allow={["super_admin", "accountant"]}>
              <DiscountsPage />
            </RequireRole>
          }
        />
        <Route
          path="admin/hire"
          element={
            <RequireRole allow={["super_admin"]}>
              <HireEmployeePage />
            </RequireRole>
          }
        />

        <Route path="financials" element={<Navigate to="/financial/invoices" replace />} />
      </Route>

      {/* Catch-all redirect */}
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}

export default function App() {
  return (
    <BrowserRouter>
      <AuthProvider>
        <AppRoutes />
      </AuthProvider>
    </BrowserRouter>
  );
}
