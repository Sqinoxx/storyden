export const bg = {
  // Main surfaces
  default: {
    value: {
      _light: "{colors.neutral.light.3}",
      _dark: "{colors.slate.dark.2}",
    },
  },
  subtle: {
    value: {
      _light: "{colors.neutral.light.4}",
      _dark: "{colors.slate.dark.3}",
    },
  },
  muted: {
    value: {
      _light: "{colors.neutral.light.5}",
      _dark: "{colors.slate.dark.4}",
    },
  },

  // Contextual colours for states etc.
  selected: {
    value: {
      _light: "{colors.accent.light.1}",
      _dark: "{colors.accent.dark.2}",
    },
  },
  emphasized: {
    value: {
      _light: "{colors.accent.light.1}",
      _dark: "{colors.accent.dark.6}",
    },
  },
  disabled: {
    value: {
      _light: "{colors.neutral.light.2}",
      _dark: "{colors.neutral.dark.3}",
    },
  },

  // Contextual colours for alerts, badges, etc.
  destructive: {
    value: {
      _light: "{colors.tomato.light.3}",
      _dark: "{colors.tomato.dark.3}",
    },
  },
  success: {
    value: {
      _light: "{colors.green.light.3}",
      _dark: "{colors.green.dark.3}",
    },
  },
  warning: {
    value: {
      _light: "{colors.orange.light.4}",
      _dark: "{colors.amber.dark.7}",
    },
  },
  error: {
    value: {
      _light: "{colors.tomato.light.3}",
      _dark: "{colors.tomato.dark.3}",
    },
  },
  info: {
    value: {
      _light: "{colors.blue.light.3}",
      _dark: "{colors.blue.dark.3}",
    },
  },
  accent: {
    value: {
      _light: "{colors.accent.light.6}",
      _dark: "{colors.accent.dark.6}",
    },
  },

  // Used for the site's global background colour.
  site: {
    value: {
      _light: "{colors.neutral.light.1}",
      _dark: "{colors.slate.dark.1}",
    },
  },

  // Used for frosted glass panels.
  opaque: {
    value: {
      _light: "{colors.white.a11}",
      _dark: "{colors.slate.dark.a11}",
    },
  },

  // Solid stand-in for "opaque" where blurring would stutter, e.g. on phones.
  panel: {
    value: {
      _light: "{colors.white}",
      _dark: "{colors.slate.dark.2}",
    },
  },
};
