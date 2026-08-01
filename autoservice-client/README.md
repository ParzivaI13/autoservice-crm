# AutoService CRM — Client Application

React single-page application for the AutoService CRM management system.

## Stack

- **Framework**: React 19 + TypeScript + Vite
- **Styling**: Tailwind CSS
- **Routing**: React Router v7
- **HTTP Client**: Axios

## Features

- **Role-Based Views**: Tailored interfaces for Administrators (Керівник), Managers (Менеджер), and Mechanics (Механік).
- **Dashboard & Analytics**: Real-time business metrics, revenue tracking, and mechanic workload breakdown.
- **Client & Fleet Directory**: Customer management with automatic VIN decoding via the NHTSA public API.
- **Order Management**: Multi-step work order estimator (Client selection -> Services -> Parts -> Summary & Status).
- **Stock Management**: Part inventory with critical quantity indicators and arrival logging.
- **Online Payments**: Cash recording and direct Stripe Checkout session initiation.

## Setup & Running

1. **Install dependencies**:
   ```bash
   npm install
   ```

2. **Run in development mode**:
   ```bash
   npm run dev
   ```

3. **Build for production**:
   ```bash
   npm run build
   ```

## Environment Configuration

The app points to the API backend at `http://localhost:8080/api` by default (see `src/api.ts`).
