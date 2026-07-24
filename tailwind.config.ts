import type { Config } from "tailwindcss";
import daisyui from "daisyui";
import * as daisyuiThemes from "daisyui/src/theming/themes";

export default {
  content: [
    "./internal/view/web/**/*.go",
    "./internal/view/static/js/init-dialogs.js",
  ],
  plugins: [daisyui as any],
  daisyui: {
    logs: false,
    themes: [
      {
        light: {
          ...daisyuiThemes.light,
          primary: "#2476f3",
          secondary: "#ff7448",
          neutral: "#17181a",
          "base-100": "#ffffff",
          "base-200": "#f5f6f7",
          "base-300": "#e7e9ec",
          "success-content": "#ffffff",
          "error-content": "#ffffff",
        },
        dark: {
          ...daisyuiThemes.dracula,
          primary: "#2476f3",
          secondary: "#ff7448",
          neutral: "#17181a",
          "base-100": "#1b1d22",
          "base-200": "#14161a",
          "base-300": "#292c33",
        },
      },
    ],
    darkTheme: "dark",
  },
  theme: {
    screens: {
      desk: "768px", // only one breakpoint to keep it simple
    },
    extend: {},
  },
} satisfies Config;
