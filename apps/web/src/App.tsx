import { BrowserRouter, Outlet, Route, Routes } from "react-router-dom";
import { Providers } from "@/components/providers";
import { SiteHeader } from "@/components/site-header";
import {
  DashboardGate,
  RequireAuth,
  SignedInHomeRedirect,
} from "@/components/guards";
import HomePage from "@/pages/HomePage";
import PrivacyPage from "@/pages/PrivacyPage";
import TermsPage from "@/pages/TermsPage";
import OnboardingPage from "@/pages/OnboardingPage";
import AlexaConsentPage from "@/pages/AlexaConsentPage";
import DashboardOverviewPage from "@/pages/DashboardOverviewPage";
import DashboardCoursesPage from "@/pages/DashboardCoursesPage";
import DashboardTasksPage from "@/pages/DashboardTasksPage";
import DashboardCalendarPage from "@/pages/DashboardCalendarPage";
import DashboardChatPage from "@/pages/DashboardChatPage";

function MarketingLayout() {
  return (
    <>
      <SiteHeader />
      <main>
        <Outlet />
      </main>
    </>
  );
}

export default function App() {
  return (
    <BrowserRouter>
      <Providers>
        <Routes>
          <Route element={<MarketingLayout />}>
            <Route
              path="/"
              element={
                <>
                  <SignedInHomeRedirect />
                  <HomePage />
                </>
              }
            />
            <Route path="/privacy" element={<PrivacyPage />} />
            <Route path="/terms" element={<TermsPage />} />
            <Route
              path="/onboarding"
              element={
                <RequireAuth>
                  <OnboardingPage />
                </RequireAuth>
              }
            />
            <Route
              path="/oauth/alexa/consent"
              element={
                <RequireAuth>
                  <AlexaConsentPage />
                </RequireAuth>
              }
            />
          </Route>
          <Route
            path="/dashboard"
            element={
              <RequireAuth>
                <DashboardGate />
              </RequireAuth>
            }
          >
            <Route index element={<DashboardOverviewPage />} />
            <Route path="courses" element={<DashboardCoursesPage />} />
            <Route path="tasks" element={<DashboardTasksPage />} />
            <Route path="calendar" element={<DashboardCalendarPage />} />
            <Route path="chat" element={<DashboardChatPage />} />
          </Route>
        </Routes>
      </Providers>
    </BrowserRouter>
  );
}
