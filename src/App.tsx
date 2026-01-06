import {BrowserRouter as Router, Route, Routes, Navigate } from 'react-router-dom';
import './App.css'
import Login from './pages/auth/login/login';
import Dashboard from './pages/dashboard/dashboard';
import Layout from './layouts/layout';
import Projects from './pages/projects/projects';
import { UsersDashboard } from './pages/users-dashboard/users-dashboard';
import { DepManagement } from './pages/department-management/dep-management';
function App() {

  return (
    <Router>
        <Routes>
          <Route path="/" element={<Navigate to="/login" replace />} />
          <Route path="/login" element={<Login />} />
          <Route element={<Layout />}>
              <Route path="/dashboard" element={<Dashboard />} />
              <Route path="/projects" element={<Projects />} />
              <Route path="/users-dashboard" element={<UsersDashboard />} />
              <Route path="/dep-management" element={<DepManagement />} />

          </Route>
        </Routes>
    </Router>
  )
}

export default App
