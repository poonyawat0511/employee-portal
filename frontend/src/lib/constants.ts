export const APP_NAME = "Employee Portal";

export const ROUTES = {
  login: "/login",
  profile: "/profile",
  history: "/history",
} as const;

// Must match the backend's MAX_PHOTO_MB (whole MB). NEXT_PUBLIC_* is inlined at build
// time, so changing it needs a rebuild/redeploy.
const DEFAULT_MAX_PHOTO_MB = 2;
const envMaxPhotoMb = Number(process.env.NEXT_PUBLIC_MAX_PHOTO_MB);

export const MAX_PHOTO_MB =
  Number.isInteger(envMaxPhotoMb) && envMaxPhotoMb > 0 ? envMaxPhotoMb : DEFAULT_MAX_PHOTO_MB;
export const MAX_PHOTO_BYTES = MAX_PHOTO_MB * 1024 * 1024;

// Must match the content types the backend sniffs and accepts.
export const PHOTO_TYPES = ["image/jpeg", "image/png", "image/webp"];
export const PHOTO_TYPES_LABEL = "JPEG, PNG or WebP";
