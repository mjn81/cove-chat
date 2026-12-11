import preset from '@cove-suite/tokens/preset'

/** @type {import('tailwindcss').Config} */
export default {
  // Colours, radii, shadows and the base font stack come from the shared preset; this file adds what is Chat-only.
  presets: [preset],
  darkMode: ["class"],
  content: [
    './pages/**/*.{ts,tsx}',
    './components/**/*.{ts,tsx}',
    './app/**/*.{ts,tsx}',
    './src/**/*.{ts,tsx}',
    // The shared components carry Tailwind class names; scan the built package (pnpm resolves it through the symlink).
    './node_modules/@cove-suite/ui/dist/**/*.js',
  ],
  theme: {
    container: {
      center: true,
      padding: "2rem",
      screens: {
        "2xl": "1400px",
      },
    },
    extend: {
      keyframes: {
        // Brief highlight on a message whose text was just copied, plus the "Copied" pill popping in.
        "copy-flash": { "0%": { backgroundColor: "hsl(var(--primary) / 0.28)" }, "100%": { backgroundColor: "hsl(var(--primary) / 0)" } },
        "copy-pop": { "0%": { opacity: "0", transform: "translateY(6px) scale(0.9)" }, "15%": { opacity: "1", transform: "translateY(0) scale(1)" }, "80%": { opacity: "1" }, "100%": { opacity: "0", transform: "translateY(-2px)" } },
      },
      animation: {
        "copy-flash": "copy-flash 900ms ease-out",
        "copy-pop": "copy-pop 1400ms ease-out forwards",
      },
      fontFamily: {
        sans: ["-apple-system", "BlinkMacSystemFont", "SF Pro Text", "Vazirmatn", "var(--emoji-font)", "ui-sans-serif", "system-ui", "Segoe UI", "Roboto", "Helvetica Neue", "Arial", "Noto Sans", "sans-serif"],
      },
    },
  },
  plugins: [],
}
