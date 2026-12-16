import { createContext, useContext } from "react";

/** "page" = /app/chat (14/22), "dock" = right dock (13/20, shorter charts). */
export type Density = "page" | "dock";
export const DensityContext = createContext<Density>("page");
export const useDensity = () => useContext(DensityContext);
