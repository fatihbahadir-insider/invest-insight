/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        background: '#0f1115',
        surface: '#171a21',
        border: '#262b36',
        primary: {
          DEFAULT: '#3b82f6',
          hover: '#2563eb',
        },
        success: '#22c55e',
        danger: '#ef4444',
        muted: '#8b93a7',
      },
    },
  },
  plugins: [],
}
