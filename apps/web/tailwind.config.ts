import type { Config } from "tailwindcss";

const config: Config = {
  content: [
    "./app/**/*.{ts,tsx}",
    "./components/**/*.{ts,tsx}",
    "./lib/**/*.{ts,tsx}"
  ],
  theme: {
    extend: {
      colors: {
        ink: "#211A2D",
        mist: "#F8F4FA",
        lilac: {
          DEFAULT: "#D9C7FF",
          dark: "#B89EFF",
          light: "#EDE5FF",
          glow: "rgba(217, 199, 255, 0.4)"
        },
        peach: {
          DEFAULT: "#FFD8C7",
          light: "#FFE8DD",
          dark: "#FFBFA3"
        },
        mint: {
          DEFAULT: "#C9F2E3",
          light: "#E0F9EF",
          dark: "#A3E8CF"
        },
        sky: {
          DEFAULT: "#C8E5FF",
          light: "#E0F0FF",
          dark: "#A3D4FF"
        }
      },
      boxShadow: {
        soft: "0 8px 32px rgba(82, 61, 112, 0.08)",
        "soft-lg": "0 16px 48px rgba(82, 61, 112, 0.12)",
        glow: "0 0 40px rgba(217, 199, 255, 0.3)",
        "glow-sm": "0 0 20px rgba(217, 199, 255, 0.2)",
        "inner-soft": "inset 0 2px 8px rgba(82, 61, 112, 0.06)"
      },
      borderRadius: {
        "4xl": "2rem",
        "5xl": "2.5rem"
      },
      animation: {
        "fade-in": "fade-in 0.4s ease-out forwards",
        "slide-up": "slide-up 0.5s ease-out forwards",
        "pulse-soft": "pulse-soft 2s ease-in-out infinite",
        shimmer: "shimmer 1.5s ease-in-out infinite"
      },
      backdropBlur: {
        xs: "2px"
      },
      backgroundImage: {
        "gradient-primary": "linear-gradient(135deg, #D9C7FF 0%, #C8E5FF 50%, #C9F2E3 100%)",
        "gradient-warm": "linear-gradient(135deg, #FFD8C7 0%, #D9C7FF 100%)",
        "gradient-card": "linear-gradient(180deg, rgba(255,255,255,0.9) 0%, rgba(248,244,250,0.85) 100%)",
        "gradient-dark": "linear-gradient(135deg, #211A2D 0%, #3D2E5C 100%)"
      }
    }
  },
  plugins: []
};

export default config;
