"use client";

// Client-rendered because theSVG scopes gradient ids with useId(), which repeats across
// Server Components: a visible icon would then use a hidden copy's gradient and not paint.
import GoogleAntigravity from "@thesvg/react/google-antigravity";
import Linux from "@thesvg/react/linux";
import PowerShell from "@thesvg/react/powershell";
import VisualStudioCode from "@thesvg/react/visual-studio-code";
import Zed from "@thesvg/react/zed";

export { GoogleAntigravity, Linux, PowerShell, VisualStudioCode, Zed };
