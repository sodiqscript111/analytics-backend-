const fontDefinitions = {
  inter: {
    label: "Inter",
    stack: '"Inter", "Segoe UI", system-ui, sans-serif',
  },
  roboto: {
    label: "Roboto",
    stack: '"Roboto", "Segoe UI", system-ui, sans-serif',
  },
  poppins: {
    label: "Poppins",
    stack: '"Poppins", "Segoe UI", system-ui, sans-serif',
  },
  geist: {
    label: "Geist",
    stack: '"Segoe UI", system-ui, sans-serif',
  },
  geistMono: {
    label: "Geist Mono",
    stack: '"Consolas", "SFMono-Regular", "Courier New", monospace',
  },
  jakarta: {
    label: "Plus Jakarta Sans",
    stack: '"Plus Jakarta Sans", "Segoe UI", system-ui, sans-serif',
  },
  nunito: {
    label: "Nunito",
    stack: '"Nunito", "Segoe UI", system-ui, sans-serif',
  },
  gabriela: {
    label: "Gabriela",
    stack: '"Gabriela", Georgia, serif',
  },
  outfit: {
    label: "Outfit",
    stack: '"Outfit", "Segoe UI", system-ui, sans-serif',
  },
  manrope: {
    label: "Manrope",
    stack: '"Manrope", "Segoe UI", system-ui, sans-serif',
  },
  dmSans: {
    label: "DM Sans",
    stack: '"DM Sans", "Segoe UI", system-ui, sans-serif',
  },
  greatVibes: {
    label: "Great Vibes",
    stack: '"Segoe Script", "Brush Script MT", cursive',
  },
} as const;

export type FontKey = keyof typeof fontDefinitions;

export const fontRegistry = Object.fromEntries(
  Object.entries(fontDefinitions).map(([key, definition]) => [
    key,
    {
      label: definition.label,
      font: {
        variable: "",
        style: {
          fontFamily: definition.stack,
        },
      },
    },
  ]),
) as {
  [K in FontKey]: {
    label: (typeof fontDefinitions)[K]["label"];
    font: {
      variable: string;
      style: {
        fontFamily: (typeof fontDefinitions)[K]["stack"];
      };
    };
  };
};

export const fontVars = "";

export const fontOptions = (Object.entries(fontRegistry) as Array<[FontKey, (typeof fontRegistry)[FontKey]]>).map(
  ([key, font]) => ({
    key,
    label: font.label,
    variable: font.font.variable,
  }),
);
