export type MoonPhaseCode =
  | "new_moon"
  | "waxing_crescent"
  | "first_quarter"
  | "waxing_gibbous"
  | "full_moon"
  | "waning_gibbous"
  | "last_quarter"
  | "waning_crescent";

export const phaseNameTh: Record<MoonPhaseCode, string> = {
  new_moon: "\u0e08\u0e33\u0e25\u0e4c\u0e14\u0e31\u0e1a",
  waxing_crescent: "\u0e02\u0e49\u0e32\u0e27\u0e40\u0e02\u0e37\u0e48\u0e2d\u0e40\u0e2a\u0e37\u0e48\u0e2d\u0e27",
  first_quarter: "\u0e04\u0e23\u0e36\u0e48\u0e07\u0e25\u0e39\u0e22\u0e40\u0e02\u0e37\u0e48\u0e2d\u0e02\u0e32\u0e27",
  waxing_gibbous: "\u0e02\u0e49\u0e32\u0e27\u0e40\u0e02\u0e37\u0e48\u0e2d\u0e40\u0e40\u0e23\u0e32\u0e15\u0e36\u0e48\u0e07\u0e25\u0e39\u0e22",
  full_moon: "\u0e08\u0e33\u0e25\u0e4c\u0e40\u0e1e\u0e37\u0e48\u0e2d\u0e1e",
  waning_gibbous: "\u0e02\u0e49\u0e32\u0e27\u0e31\u0e23\u0e23\u0e30\u0e40\u0e02\u0e37\u0e48\u0e2d\u0e40\u0e40\u0e23\u0e32\u0e15\u0e36\u0e48\u0e07\u0e25\u0e39\u0e22",
  last_quarter: "\u0e04\u0e23\u0e36\u0e48\u0e07\u0e25\u0e39\u0e22\u0e40\u0e02\u0e37\u0e48\u0e2d\u0e40\u0e23\u0e30\u0e21",
  waning_crescent: "\u0e02\u0e49\u0e32\u0e27\u0e31\u0e23\u0e23\u0e30\u0e40\u0e02\u0e37\u0e48\u0e2d\u0e40\u0e2a\u0e37\u0e48\u0e2d\u0e27"
};

export const phaseNameEn: Record<MoonPhaseCode, string> = {
  new_moon: "New Moon",
  waxing_crescent: "Waxing Crescent",
  first_quarter: "First Quarter",
  waxing_gibbous: "Waxing Gibbous",
  full_moon: "Full Moon",
  waning_gibbous: "Waning Gibbous",
  last_quarter: "Last Quarter",
  waning_crescent: "Waning Crescent"
};

export function formatDistanceKm(km?: number): string {
  if (km == null) return "—";
  return `${Math.round(km).toLocaleString()} km`;
}

export function formatDiameterArcsec(arcsec?: number): string {
  if (arcsec == null) return "\u2014";
  return `${arcsec.toFixed(1)}"`;
}

export function formatCoord(deg?: number): string {
  if (deg == null) return "\u2014";
  const dir = deg >= 0 ? "E" : "W";
  return `${Math.abs(deg).toFixed(1)}\u00b0 ${dir}`;
}

export function formatCoordLat(deg?: number): string {
  if (deg == null) return "\u2014";
  const dir = deg >= 0 ? "N" : "S";
  return `${Math.abs(deg).toFixed(1)}\u00b0 ${dir}`;
}
