package theme

import (
	"fmt"
	"sync/atomic"

	"github.com/govex-go/govex/pkg/styles"
)

// IntegrationTool describes an external tool tile displayed on an IntegrationCard.
type IntegrationTool struct {
	ID                   string
	Name                 string
	Icon                 string
	Color                string
	Bidi                 bool
	DefaultConnected     bool
	ConnectedCaption     string
	DisconnectedCaption  string
	ConnectedAnnounce    string
	DisconnectedAnnounce string
}

// DefaultTandemTools returns the 6 generic tools configured for the Tandem feature card.
func DefaultTandemTools() []IntegrationTool {
	return []IntegrationTool{
		{
			ID:                   "calendar",
			Name:                 "Calendar",
			Icon:                 "calendar",
			Color:                "#3f7bff",
			Bidi:                 true,
			DefaultConnected:     true,
			ConnectedCaption:     "Calendar: two-way sync for team schedules.",
			DisconnectedCaption:  "Calendar: not connected yet — click to connect.",
			ConnectedAnnounce:    "Calendar connected.",
			DisconnectedAnnounce: "Calendar disconnected.",
		},
		{
			ID:                   "email",
			Name:                 "Email",
			Icon:                 "mail",
			Color:                "#f0932b",
			Bidi:                 false,
			DefaultConnected:     true,
			ConnectedCaption:     "Email: requests become tasks.",
			DisconnectedCaption:  "Email: not connected yet — click to connect.",
			ConnectedAnnounce:    "Email connected.",
			DisconnectedAnnounce: "Email disconnected.",
		},
		{
			ID:                   "team-chat",
			Name:                 "Team Chat",
			Icon:                 "message",
			Color:                "#8b5cf6",
			Bidi:                 true,
			DefaultConnected:     true,
			ConnectedCaption:     "Team Chat: alerts and status updates stay in sync.",
			DisconnectedCaption:  "Team Chat: not connected yet — click to connect.",
			ConnectedAnnounce:    "Team Chat connected.",
			DisconnectedAnnounce: "Team Chat disconnected.",
		},
		{
			ID:                   "docs",
			Name:                 "Docs",
			Icon:                 "docs",
			Color:                "#10a37f",
			Bidi:                 true,
			DefaultConnected:     true,
			ConnectedCaption:     "Docs: meeting notes and briefs linked to every project.",
			DisconnectedCaption:  "Docs: not connected yet — click to connect.",
			ConnectedAnnounce:    "Docs connected.",
			DisconnectedAnnounce: "Docs disconnected.",
		},
		{
			ID:                   "payments",
			Name:                 "Payments",
			Icon:                 "payments",
			Color:                "#e2557a",
			Bidi:                 false,
			DefaultConnected:     false,
			ConnectedCaption:     "Payments: automatic tracking for invoices and budgets.",
			DisconnectedCaption:  "Payments: not connected yet — click to connect.",
			ConnectedAnnounce:    "Payments connected.",
			DisconnectedAnnounce: "Payments disconnected.",
		},
		{
			ID:                   "storage",
			Name:                 "File Storage",
			Icon:                 "storage",
			Color:                "#4b5563",
			Bidi:                 true,
			DefaultConnected:     false,
			ConnectedCaption:     "File Storage: attachments synced in both directions.",
			DisconnectedCaption:  "File Storage: not connected yet — click to connect.",
			ConnectedAnnounce:    "File Storage connected.",
			DisconnectedAnnounce: "File Storage disconnected.",
		},
	}
}

// DefaultTandemConnected returns the initial connection state for Tandem (4 of 6 connected).
func DefaultTandemConnected() []bool {
	return []bool{true, true, true, true, false, false}
}

// CountConnected returns the number of true entries in states.
func CountConnected(states []bool) int {
	n := 0
	for _, ok := range states {
		if ok {
			n++
		}
	}
	return n
}

var integrationCardSeq atomic.Uint64

// NextIntegrationCardID returns a unique DOM id for an IntegrationCard instance.
func NextIntegrationCardID() string {
	return fmt.Sprintf("vx-ic-%d", integrationCardSeq.Add(1))
}

// InitialTraceDash returns the initial SVG stroke-dasharray attribute value for a routed trace.
func InitialTraceDash(connected bool) string {
	if connected {
		return "none"
	}
	return "3 5"
}

// TandemHaloAngleProperty registers the typed CSS Houdini @property angle used to rotate
// the independent conic-gradient halo behind the Tandem product tile.
var TandemHaloAngleProperty = styles.DefineProperty("--vx-tandem-angle", "<angle>", "0deg", false)

// TandemHaloSpinKeyframes rotates --vx-tandem-angle smoothly from 0deg to 360deg.
var TandemHaloSpinKeyframes = styles.DefineKeyframes("vexui-tandem-halo-spin", map[string]styles.Style{
	"from": {Extra: map[string]string{"--vx-tandem-angle": "0deg"}},
	"to":   {Extra: map[string]string{"--vx-tandem-angle": "360deg"}},
})

// IntegrationCardStyle returns the outer white card container style.
func IntegrationCardStyle() styles.Style {
	return styles.Style{
		Width:         "100%",
		MaxWidth:      "640px",
		Padding:       "22px",
		Radius:        "26px",
		Bg:            "#ffffff",
		Color:         "#14171c",
		Border:        "1px solid rgba(15, 23, 42, 0.07)",
		Shadow:        "0 24px 60px -16px rgba(15, 23, 42, 0.12), 0 4px 18px -4px rgba(15, 23, 42, 0.05)",
		FontFamily:    Active.Typography.FontSans,
		BoxSizing:     "border-box",
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "20px",
		Dark: &styles.Style{
			Bg:     "#111827",
			Color:  "#f8fafc",
			Border: "1px solid rgba(148, 163, 184, 0.16)",
			Shadow: "0 24px 60px -16px rgba(0, 0, 0, 0.45), 0 4px 18px -4px rgba(0, 0, 0, 0.25)",
		},
	}
}

// IntegrationStageStyle returns the 290px animation stage container style.
func IntegrationStageStyle() styles.Style {
	return styles.Style{
		Position:  "relative",
		Height:    "290px",
		Radius:    "18px",
		Overflow:  "hidden",
		Bg:        "linear-gradient(180deg, #fafcff 0%, #f3f7ff 56%, #e3edff 100%)",
		Border:    "1px solid rgba(63, 123, 255, 0.09)",
		BoxSizing: "border-box",
		Extra:     map[string]string{"isolation": "isolate"},
		Dark: &styles.Style{
			Bg:     "linear-gradient(180deg, #0f172a 0%, #131f38 56%, #18294a 100%)",
			Border: "1px solid rgba(96, 165, 250, 0.14)",
		},
	}
}

// IntegrationDotGridStyle returns the 16px oval-masked dot grid overlay inside the stage.
func IntegrationDotGridStyle() styles.Style {
	return styles.Style{
		Position:           "absolute",
		Inset:              "0",
		PointerEvents:      "none",
		ZIndex:             "0",
		Bg:                 "radial-gradient(circle, rgba(63, 123, 255, 0.24) 1.15px, transparent 1.15px)",
		BackgroundSize:     "16px 16px",
		BackgroundPosition: "center center",
		Extra: map[string]string{
			"mask-image":         "radial-gradient(ellipse 70% 68% at 50% 50%, #000 32%, transparent 100%)",
			"-webkit-mask-image": "radial-gradient(ellipse 70% 68% at 50% 50%, #000 32%, transparent 100%)",
		},
	}
}

// IntegrationSvgStyle returns the SVG overlay style holding routed PCB traces and light packets.
func IntegrationSvgStyle() styles.Style {
	return styles.Style{
		Position:      "absolute",
		Inset:         "0",
		Width:         "100%",
		Height:        "100%",
		PointerEvents: "none",
		ZIndex:        "1",
		Overflow:      "visible",
	}
}

// IntegrationToolsRowStyle returns the centered top row containing the tool button tiles.
func IntegrationToolsRowStyle() styles.Style {
	return styles.Style{
		Position:       "relative",
		ZIndex:         "5",
		PaddingTop:     "22px",
		PaddingLeft:    "14px",
		PaddingRight:   "14px",
		Display:        "flex",
		JustifyContent: "center",
		AlignItems:     "center",
		Gap:            "clamp(8px, 3vw, 22px)",
		BoxSizing:      "border-box",
	}
}

// IntegrationToolTileStyle returns the style for a 54px interactive tool tile button.
func IntegrationToolTileStyle(connected bool) styles.Style {
	opacity := "0.55"
	if connected {
		opacity = "1"
	}
	return styles.Style{
		Position:       "relative",
		Width:          "54px",
		Height:         "54px",
		FlexShrink:     "0",
		Radius:         "15px",
		Bg:             "#ffffff",
		Border:         "1px solid rgba(15, 23, 42, 0.08)",
		Shadow:         "0 2px 6px rgba(15, 23, 42, 0.06), 0 1px 2px rgba(15, 23, 42, 0.04)",
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Padding:        "0",
		Cursor:         "pointer",
		Opacity:        opacity,
		BoxSizing:      "border-box",
		Transition:     "transform 0.18s ease, box-shadow 0.18s ease, opacity 0.18s ease, border-color 0.18s ease",
		Hover: &styles.Style{
			Transform: "translateY(-2px)",
			Shadow:    "0 8px 18px rgba(15, 23, 42, 0.10)",
			Opacity:   "1",
		},
		FocusVisible: &styles.Style{
			Outline:       "2.5px solid #2563eb",
			OutlineOffset: "3px",
			Opacity:       "1",
		},
		ReducedMotion: &styles.Style{
			Transition: "none",
			Hover:      &styles.Style{Transform: "none"},
		},
		Dark: &styles.Style{
			Bg:     "#1e293b",
			Border: "1px solid rgba(148, 163, 184, 0.22)",
			Shadow: "0 2px 8px rgba(0, 0, 0, 0.28)",
			Hover: &styles.Style{
				BorderColor: "rgba(148, 163, 184, 0.45)",
				Shadow:      "0 8px 20px rgba(0, 0, 0, 0.40)",
				Opacity:     "1",
			},
		},
	}
}

// IntegrationPlusBadgeStyle returns the small black "+" corner badge for disconnected tools.
func IntegrationPlusBadgeStyle() styles.Style {
	return styles.Style{
		Position:       "absolute",
		Top:            "-5px",
		Right:          "-5px",
		Width:          "18px",
		Height:         "18px",
		Radius:         "9999px",
		Bg:             "#14171c",
		Color:          "#ffffff",
		Border:         "2px solid #ffffff",
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		PointerEvents:  "none",
		BoxSizing:      "border-box",
		Dark: &styles.Style{
			Bg:     "#f8fafc",
			Color:  "#14171c",
			Border: "2px solid #1e293b",
		},
	}
}

// IntegrationHaloStyle returns the independent sibling conic-gradient halo placed behind
// the product tile (never a ::before pseudo-element with negative z-index).
func IntegrationHaloStyle() styles.Style {
	return styles.Style{
		Position:      "absolute",
		Bottom:        "22px",
		Left:          "50%",
		Transform:     "translateX(-50%)",
		Width:         "100px",
		Height:        "100px",
		Radius:        "28px",
		ZIndex:        "2",
		PointerEvents: "none",
		Bg:            "conic-gradient(from var(--vx-tandem-angle), #3f7bff, #f0932b, #8b5cf6, #10a37f, #e2557a, #3f7bff)",
		Filter:        "blur(10px)",
		Opacity:       "0.5",
		Animation:     "vexui-tandem-halo-spin 9s linear infinite",
		Property:      &TandemHaloAngleProperty,
		Keyframe:      &TandemHaloSpinKeyframes,
		ReducedMotion: &styles.Style{
			Animation: "none",
		},
	}
}

// IntegrationPulseLayerStyle returns the layer holding expanding packet-arrival pulse rings.
func IntegrationPulseLayerStyle() styles.Style {
	return styles.Style{
		Position:      "absolute",
		Bottom:        "30px",
		Left:          "50%",
		Transform:     "translateX(-50%)",
		Width:         "84px",
		Height:        "84px",
		ZIndex:        "3",
		PointerEvents: "none",
	}
}

// IntegrationProductTileStyle returns the dark 84px centered Tandem product tile.
func IntegrationProductTileStyle() styles.Style {
	return styles.Style{
		Position:       "absolute",
		Bottom:         "30px",
		Left:           "50%",
		Transform:      "translateX(-50%)",
		Width:          "84px",
		Height:         "84px",
		Radius:         "24px",
		Bg:             "#14171c",
		Border:         "1px solid rgba(255, 255, 255, 0.12)",
		Shadow:         "0 14px 28px -8px rgba(20, 23, 28, 0.42), inset 0 1px 0 rgba(255, 255, 255, 0.14)",
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "center",
		ZIndex:         "4",
		PointerEvents:  "none",
		BoxSizing:      "border-box",
	}
}

// IntegrationCaptionStyle returns the hover/focus caption bar rendered beneath the product tile.
func IntegrationCaptionStyle() styles.Style {
	return styles.Style{
		Position:      "absolute",
		Bottom:        "6px",
		Left:          "50%",
		Transform:     "translateX(-50%)",
		ZIndex:        "5",
		PointerEvents: "none",
		MaxWidth:      "calc(100% - 28px)",
		FontSize:      "12px",
		FontWeight:    "500",
		LineHeight:    "18px",
		Color:         "#334155",
		WhiteSpace:    "nowrap",
		Overflow:      "hidden",
		TextOverflow:  "ellipsis",
		Opacity:       "0",
		Transition:    "opacity 0.16s ease",
		ReducedMotion: &styles.Style{Transition: "none"},
		Dark: &styles.Style{
			Color: "#cbd5e1",
		},
	}
}

// IntegrationBodyStyle returns the text container below the animation stage.
func IntegrationBodyStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "10px",
		Padding:       "0 4px 2px 4px",
	}
}

// IntegrationTitleStyle returns the 21px/650 heading style below the stage.
func IntegrationTitleStyle() styles.Style {
	return styles.Style{
		Margin:        "0",
		FontSize:      "21px",
		FontWeight:    "650",
		LineHeight:    "1.28",
		LetterSpacing: "-0.02em",
		Color:         "#14171c",
		Dark: &styles.Style{
			Color: "#f8fafc",
		},
	}
}

// IntegrationDescStyle returns the supporting paragraph style below the title.
func IntegrationDescStyle() styles.Style {
	return styles.Style{
		Margin:     "0",
		FontSize:   "14.5px",
		LineHeight: "1.55",
		Color:      "#4b5563",
		Dark: &styles.Style{
			Color: "#94a3b8",
		},
	}
}

// IntegrationFooterStyle returns the footer row holding the connection status and pill CTA.
func IntegrationFooterStyle() styles.Style {
	return styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		FlexWrap:       "wrap",
		Gap:            "12px",
		MarginTop:      "6px",
	}
}

// IntegrationStatusRowStyle returns the tabular-nums connection count row style.
func IntegrationStatusRowStyle() styles.Style {
	return styles.Style{
		Display:            "inline-flex",
		AlignItems:         "center",
		Gap:                "8px",
		FontSize:           "13.5px",
		FontWeight:         "500",
		Color:              "#374151",
		FontVariantNumeric: "tabular-nums",
		Dark: &styles.Style{
			Color: "#cbd5e1",
		},
	}
}

// IntegrationStatusDotStyle returns the green live status indicator dot.
func IntegrationStatusDotStyle() styles.Style {
	return styles.Style{
		Width:      "8px",
		Height:     "8px",
		Radius:     "9999px",
		Bg:         "#10b981",
		Shadow:     "0 0 0 3px rgba(16, 185, 129, 0.18)",
		FlexShrink: "0",
	}
}

// IntegrationPillLinkStyle returns the dark pill-shaped action link style.
func IntegrationPillLinkStyle() styles.Style {
	return styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "6px",
		Padding:        "9px 16px",
		Radius:         "9999px",
		Bg:             "#14171c",
		Color:          "#ffffff",
		FontSize:       "13.5px",
		FontWeight:     "550",
		TextDecoration: "none",
		Transition:     "background 0.15s ease, transform 0.15s ease",
		Hover: &styles.Style{
			Bg:        "#262b34",
			Transform: "translateY(-1px)",
		},
		FocusVisible: &styles.Style{
			Outline:       "2.5px solid #2563eb",
			OutlineOffset: "3px",
		},
		ReducedMotion: &styles.Style{
			Transition: "none",
			Hover:      &styles.Style{Transform: "none"},
		},
		Dark: &styles.Style{
			Bg:    "#f8fafc",
			Color: "#0f172a",
			Hover: &styles.Style{
				Bg: "#e2e8f0",
			},
		},
	}
}

// IntegrationSrOnlyStyle returns a visually-hidden accessible live-region style.
func IntegrationSrOnlyStyle() styles.Style {
	return styles.Style{
		Position:   "absolute",
		ClipPath:   "inset(50%)",
		Overflow:   "hidden",
		Width:      "1px",
		Height:     "1px",
		Margin:     "-1px",
		Padding:    "0",
		Border:     "0",
		WhiteSpace: "nowrap",
	}
}

// IntegrationCardScript returns the scoped browser JavaScript hook registered via
// ctx.ClientEffectKey for dynamic SVG trace routing, hover/focus highlighting,
// progressive draw-in animations, light packets, arrival pulses, and visibility gating.
func IntegrationCardScript(cardID string) string {
	return fmt.Sprintf(`(() => {
  const card = document.getElementById(%q);
  if (!card) return;
  const stage = card.querySelector("[data-tandem-stage]");
  const svg = card.querySelector("[data-tandem-svg]");
  const packetLayer = card.querySelector("[data-tandem-packets]");
  const pulseLayer = card.querySelector("[data-tandem-pulses]");
  const hub = card.querySelector("[data-tandem-hub]");
  const caption = card.querySelector("[data-tandem-caption]");
  if (!stage || !svg || !packetLayer || !pulseLayer || !hub || !caption) return;

  const SVG_NS = "http://www.w3.org/2000/svg";
  const DEFAULT_TRACE_COLOR = "#d7dbe3";
  const PACKET_SPACING = 6;
  const PACKET_RADII = [3.2, 2.6, 2.0, 1.4];
  const PACKET_OPACITIES = [1.0, 0.72, 0.45, 0.22];
  const DRAW_DURATION = 900;
  const PULSE_DURATION = 680;
  const HUB_GLOW_DURATION = 340;

  let disposed = false;
  let rafId = 0;
  let lastTs = 0;
  let isVisible = true;
  let hoveredIdx = -1;
  let focusedIdx = -1;
  let isInternal = false;

  const motionQuery = window.matchMedia ? window.matchMedia("(prefers-reduced-motion: reduce)") : null;
  let reducedMotion = motionQuery ? motionQuery.matches : false;

  const getButtons = () => Array.from(card.querySelectorAll("[data-tool-idx]"));
  const getPaths = () => Array.from(svg.querySelectorAll("[data-trace-idx]"));

  const count = getButtons().length;
  const pathData = new Array(count).fill("");
  const pathLengths = new Array(count).fill(0);
  const prevConnected = getButtons().map((b) => b.getAttribute("data-connected") === "true");
  const drawAnims = new Map();
  const nextSpawn = new Array(count).fill(0);
  let packets = [];
  let pulses = [];
  let hubGlowUntil = 0;
  let hubGlowColor = "";
  let cachedViewBox = "";

  const randomBetween = (min, max) => min + Math.random() * (max - min);
  const selectedIndex = () => (hoveredIdx !== -1 ? hoveredIdx : focusedIdx);

  const scheduleNext = (idx, now, immediate) => {
    if (immediate) {
      nextSpawn[idx] = now;
      return;
    }
    const sel = selectedIndex() === idx;
    const minMs = sel ? 650 : 1300;
    const maxMs = sel ? 1450 : 2900;
    nextSpawn[idx] = now + randomBetween(minMs, maxMs);
  };

  const withInternal = (fn) => {
    isInternal = true;
    try {
      fn();
    } finally {
      isInternal = false;
    }
  };

  const applyTraceStyles = () => {
    const sel = selectedIndex();
    const btns = getButtons();
    const paths = getPaths();
    withInternal(() => {
      if (cachedViewBox && svg.getAttribute("viewBox") !== cachedViewBox) {
        svg.setAttribute("viewBox", cachedViewBox);
      }
      paths.forEach((p, i) => {
        const btn = btns[i];
        if (!btn) return;
        const d = pathData[i];
        if (d && p.getAttribute("d") !== d) {
          p.setAttribute("d", d);
        }
        const connected = btn.getAttribute("data-connected") === "true";
        const color = btn.getAttribute("data-color") || DEFAULT_TRACE_COLOR;
        const drawing = drawAnims.has(i);
        if (sel === i) {
          p.setAttribute("stroke", color);
          p.setAttribute("stroke-width", "2");
          p.style.opacity = "1";
        } else if (sel !== -1) {
          p.setAttribute("stroke", DEFAULT_TRACE_COLOR);
          p.setAttribute("stroke-width", "1.6");
          p.style.opacity = "0.35";
        } else {
          p.setAttribute("stroke", DEFAULT_TRACE_COLOR);
          p.setAttribute("stroke-width", "1.6");
          p.style.opacity = "1";
        }
        if (!drawing) {
          if (connected) {
            if (p.getAttribute("stroke-dasharray") !== "none") {
              p.setAttribute("stroke-dasharray", "none");
            }
            if (p.getAttribute("stroke-dashoffset") !== "0") {
              p.setAttribute("stroke-dashoffset", "0");
            }
          } else {
            if (p.getAttribute("stroke-dasharray") !== "3 5") {
              p.setAttribute("stroke-dasharray", "3 5");
            }
            if (p.getAttribute("stroke-dashoffset") !== "0") {
              p.setAttribute("stroke-dashoffset", "0");
            }
          }
        }
      });

      if (sel !== -1 && btns[sel]) {
        const b = btns[sel];
        const connected = b.getAttribute("data-connected") === "true";
        const text = connected
          ? b.getAttribute("data-caption-connected") || ""
          : b.getAttribute("data-caption-disconnected") || "";
        caption.textContent = text;
        caption.style.opacity = text ? "1" : "0";
      } else {
        caption.style.opacity = "0";
      }
    });
  };

  const computeRoutes = () => {
    const stageRect = stage.getBoundingClientRect();
    if (!stageRect.width || !stageRect.height) return;
    const hubRect = hub.getBoundingClientRect();
    const btns = getButtons();
    const paths = getPaths();
    const n = btns.length;
    cachedViewBox = "0 0 " + stageRect.width.toFixed(1) + " " + stageRect.height.toFixed(1);
    const hubCenterX = hubRect.left - stageRect.left + hubRect.width / 2;
    const hubTop = hubRect.top - stageRect.top;

    withInternal(() => {
      svg.setAttribute("viewBox", cachedViewBox);
      btns.forEach((btn, i) => {
        const p = paths[i];
        if (!p) return;
        const r = btn.getBoundingClientRect();
        const xStart = r.left - stageRect.left + r.width / 2;
        const yStart = r.bottom - stageRect.top;
        const offsetFromCenter = i - (n - 1) / 2;
        const xEnd = hubCenterX + offsetFromCenter * 12;
        const yEnd = hubTop;
        const tier = Math.floor(Math.abs(offsetFromCenter));
        const yTurn = yStart + 26 + tier * 13;
        const dx = xEnd - xStart;

        let d;
        if (Math.abs(dx) < 0.5) {
          d = "M " + xStart.toFixed(2) + " " + yStart.toFixed(2) +
              " L " + xEnd.toFixed(2) + " " + yEnd.toFixed(2);
        } else {
          const dir = dx > 0 ? 1 : -1;
          const availY1 = Math.max(0, yTurn - yStart);
          const availY2 = Math.max(0, yEnd - yTurn);
          const rad = Math.max(0, Math.min(10, Math.abs(dx) / 2, availY1 / 2, availY2 / 2));
          d = "M " + xStart.toFixed(2) + " " + yStart.toFixed(2) +
              " L " + xStart.toFixed(2) + " " + (yTurn - rad).toFixed(2) +
              " Q " + xStart.toFixed(2) + " " + yTurn.toFixed(2) + " " + (xStart + dir * rad).toFixed(2) + " " + yTurn.toFixed(2) +
              " L " + (xEnd - dir * rad).toFixed(2) + " " + yTurn.toFixed(2) +
              " Q " + xEnd.toFixed(2) + " " + yTurn.toFixed(2) + " " + xEnd.toFixed(2) + " " + (yTurn + rad).toFixed(2) +
              " L " + xEnd.toFixed(2) + " " + yEnd.toFixed(2);
        }
        pathData[i] = d;
        p.setAttribute("d", d);
        try {
          pathLengths[i] = p.getTotalLength();
        } catch {
          pathLengths[i] = 0;
        }
        const activeDraw = drawAnims.get(i);
        if (activeDraw) {
          activeDraw.len = pathLengths[i];
          p.setAttribute("stroke-dasharray", String(pathLengths[i]));
        }
      });
    });

    applyTraceStyles();
  };

  const removePacket = (pkt) => {
    if (pkt.el && pkt.el.parentNode) {
      pkt.el.parentNode.removeChild(pkt.el);
    }
  };

  const removePacketsForTool = (idx) => {
    packets = packets.filter((pkt) => {
      if (pkt.toolIdx === idx) {
        removePacket(pkt);
        return false;
      }
      return true;
    });
  };

  const clearAllPacketsAndPulses = () => {
    packets.forEach(removePacket);
    packets = [];
    pulses.forEach((pl) => {
      if (pl.el && pl.el.parentNode) pl.el.parentNode.removeChild(pl.el);
    });
    pulses = [];
    hubGlowUntil = 0;
    hub.style.boxShadow = "";
  };

  const spawnPulse = (color, now) => {
    if (reducedMotion || disposed) return;
    const ring = document.createElement("span");
    ring.setAttribute("aria-hidden", "true");
    ring.style.position = "absolute";
    ring.style.inset = "0";
    ring.style.borderRadius = "24px";
    ring.style.border = "2px solid " + color;
    ring.style.boxShadow = "0 0 18px " + color;
    ring.style.pointerEvents = "none";
    ring.style.opacity = "0.78";
    ring.style.transform = "scale(1)";
    ring.style.willChange = "transform, opacity";
    pulseLayer.appendChild(ring);
    pulses.push({ el: ring, start: now, duration: PULSE_DURATION });
    hubGlowColor = color;
    hubGlowUntil = now + HUB_GLOW_DURATION;
  };

  const spawnPacket = (idx, now, forceForward) => {
    if (reducedMotion || disposed) return;
    const btns = getButtons();
    const paths = getPaths();
    const btn = btns[idx];
    const path = paths[idx];
    if (!btn || !path) return;
    if (btn.getAttribute("data-connected") !== "true") return;
    const len = pathLengths[idx];
    if (!len || len < 1) return;

    const color = btn.getAttribute("data-color") || "#3f7bff";
    const bidi = btn.getAttribute("data-bidi") === "true";
    const reverse = !forceForward && bidi && Math.random() < 0.4;
    const baseSpeed = randomBetween(110, 160);

    const g = document.createElementNS(SVG_NS, "g");
    g.style.filter = "drop-shadow(0 0 4px " + color + ")";
    const circles = [];
    for (let k = 0; k < 4; k++) {
      const c = document.createElementNS(SVG_NS, "circle");
      c.setAttribute("r", String(PACKET_RADII[k]));
      c.setAttribute("fill", color);
      c.setAttribute("opacity", "0");
      g.appendChild(c);
      circles.push(c);
    }
    packetLayer.appendChild(g);

    packets.push({
      toolIdx: idx,
      el: g,
      circles,
      color,
      reverse,
      baseSpeed,
      dist: 0,
      len,
    });
  };

  const syncConnectionChanges = () => {
    const now = performance.now();
    const btns = getButtons();
    const paths = getPaths();

    btns.forEach((btn, i) => {
      const connected = btn.getAttribute("data-connected") === "true";
      const was = prevConnected[i];
      if (connected === was) return;
      prevConnected[i] = connected;

      const p = paths[i];
      if (connected) {
        if (reducedMotion) {
          drawAnims.delete(i);
          withInternal(() => {
            if (p) {
              p.setAttribute("stroke-dasharray", "none");
              p.setAttribute("stroke-dashoffset", "0");
            }
          });
        } else {
          const len = pathLengths[i] || 140;
          drawAnims.set(i, { start: now, duration: DRAW_DURATION, len });
          withInternal(() => {
            if (p) {
              p.setAttribute("stroke-dasharray", String(len));
              p.setAttribute("stroke-dashoffset", String(len));
            }
          });
          ensureLoop();
        }
      } else {
        drawAnims.delete(i);
        removePacketsForTool(i);
        withInternal(() => {
          if (p) {
            p.setAttribute("stroke-dasharray", "3 5");
            p.setAttribute("stroke-dashoffset", "0");
          }
        });
      }
    });

    applyTraceStyles();
  };

  const shouldRun = () => !disposed && isVisible && !document.hidden && !reducedMotion;

  const stopLoop = () => {
    if (rafId) {
      cancelAnimationFrame(rafId);
      rafId = 0;
    }
    lastTs = 0;
  };

  const tick = (now) => {
    rafId = 0;
    if (!shouldRun()) {
      return;
    }
    const dt = lastTs ? Math.min((now - lastTs) / 1000, 0.064) : 0.016;
    lastTs = now;

    const btns = getButtons();
    const paths = getPaths();
    const sel = selectedIndex();

    // 1. Progressive trace draw-in animations (0.9s)
    if (drawAnims.size > 0) {
      withInternal(() => {
        for (const [idx, anim] of Array.from(drawAnims.entries())) {
          const p = paths[idx];
          const progress = Math.min(1, (now - anim.start) / anim.duration);
          const eased = 1 - Math.pow(1 - progress, 3);
          if (progress >= 1) {
            drawAnims.delete(idx);
            if (p) {
              p.setAttribute("stroke-dasharray", "none");
              p.setAttribute("stroke-dashoffset", "0");
            }
            spawnPacket(idx, now, true);
            scheduleNext(idx, now, false);
          } else if (p) {
            p.setAttribute("stroke-dashoffset", (anim.len * (1 - eased)).toFixed(2));
          }
        }
      });
    }

    // 2. Spawn scheduled packets for connected tools
    btns.forEach((btn, idx) => {
      if (btn.getAttribute("data-connected") !== "true") return;
      if (drawAnims.has(idx)) return;
      if (!nextSpawn[idx]) {
        scheduleNext(idx, now, false);
        return;
      }
      if (now >= nextSpawn[idx]) {
        spawnPacket(idx, now, false);
        scheduleNext(idx, now, false);
      }
    });

    // 3. Advance active packets along routed SVG paths using getPointAtLength
    const alivePackets = [];
    for (const pkt of packets) {
      const path = paths[pkt.toolIdx];
      const len = pathLengths[pkt.toolIdx] || pkt.len;
      if (!path || !len) {
        removePacket(pkt);
        continue;
      }
      const speedMul = sel === pkt.toolIdx ? 1.45 : 1.0;
      pkt.dist += pkt.baseSpeed * speedMul * dt;
      const tailLimit = len + PACKET_SPACING * 3;
      if (pkt.dist >= tailLimit) {
        removePacket(pkt);
        continue;
      }
      if (!pkt.arrived && pkt.dist >= len) {
        pkt.arrived = true;
        if (!pkt.reverse) {
          spawnPulse(pkt.color, now);
        }
      }
      for (let k = 0; k < pkt.circles.length; k++) {
        const c = pkt.circles[k];
        const offsetDist = pkt.dist - k * PACKET_SPACING;
        if (offsetDist < 0 || offsetDist > len) {
          c.setAttribute("opacity", "0");
          continue;
        }
        const pos = pkt.reverse ? len - offsetDist : offsetDist;
        try {
          const pt = path.getPointAtLength(pos);
          c.setAttribute("cx", pt.x.toFixed(2));
          c.setAttribute("cy", pt.y.toFixed(2));
          c.setAttribute("opacity", String(PACKET_OPACITIES[k]));
        } catch {
          c.setAttribute("opacity", "0");
        }
      }
      alivePackets.push(pkt);
    }
    packets = alivePackets;

    // 4. Advance arrival pulse rings
    const alivePulses = [];
    for (const pl of pulses) {
      const progress = Math.min(1, (now - pl.start) / pl.duration);
      if (progress >= 1) {
        if (pl.el.parentNode) pl.el.parentNode.removeChild(pl.el);
        continue;
      }
      const eased = 1 - Math.pow(1 - progress, 3);
      const scale = 1 + eased * 0.62;
      const opacity = (1 - eased) * 0.72;
      pl.el.style.transform = "scale(" + scale.toFixed(3) + ")";
      pl.el.style.opacity = opacity.toFixed(3);
      alivePulses.push(pl);
    }
    pulses = alivePulses;

    // 5. Subtle hub glow on packet arrival
    if (hubGlowUntil > now) {
      const remain = (hubGlowUntil - now) / HUB_GLOW_DURATION;
      hub.style.boxShadow =
        "0 14px 28px -8px rgba(20, 23, 28, 0.42), 0 0 " + (14 + remain * 14).toFixed(0) +
        "px color-mix(in srgb, " + hubGlowColor + " " + Math.round(remain * 55) +
        "%%, transparent), inset 0 1px 0 rgba(255, 255, 255, 0.14)";
    } else if (hub.style.boxShadow) {
      hub.style.boxShadow = "";
    }

    if (shouldRun()) {
      rafId = requestAnimationFrame(tick);
    }
  };

  const ensureLoop = () => {
    if (shouldRun() && !rafId) {
      lastTs = 0;
      rafId = requestAnimationFrame(tick);
    }
  };

  // Delegated hover & keyboard focus selection (survives morphRoot patches)
  const onPointerOver = (e) => {
    const btn = e.target && e.target.closest ? e.target.closest("[data-tool-idx]") : null;
    if (!btn || !card.contains(btn)) return;
    const idx = Number(btn.getAttribute("data-tool-idx"));
    if (Number.isInteger(idx) && idx !== hoveredIdx) {
      hoveredIdx = idx;
      applyTraceStyles();
      if (btn.getAttribute("data-connected") === "true" && !drawAnims.has(idx)) {
        const now = performance.now();
        if (nextSpawn[idx] > now + 450) {
          nextSpawn[idx] = now + 180;
        }
      }
    }
  };
  const onPointerOut = (e) => {
    const btn = e.target && e.target.closest ? e.target.closest("[data-tool-idx]") : null;
    if (!btn || !card.contains(btn)) return;
    if (e.relatedTarget && btn.contains(e.relatedTarget)) return;
    const nextBtn = e.relatedTarget && e.relatedTarget.closest ? e.relatedTarget.closest("[data-tool-idx]") : null;
    if (!nextBtn || !card.contains(nextBtn)) {
      hoveredIdx = -1;
      applyTraceStyles();
    }
  };
  const onFocusIn = (e) => {
    const btn = e.target && e.target.closest ? e.target.closest("[data-tool-idx]") : null;
    if (!btn || !card.contains(btn)) return;
    const idx = Number(btn.getAttribute("data-tool-idx"));
    if (Number.isInteger(idx)) {
      focusedIdx = idx;
      applyTraceStyles();
    }
  };
  const onFocusOut = (e) => {
    const btn = e.target && e.target.closest ? e.target.closest("[data-tool-idx]") : null;
    if (!btn || !card.contains(btn)) return;
    const nextBtn = e.relatedTarget && e.relatedTarget.closest ? e.relatedTarget.closest("[data-tool-idx]") : null;
    if (!nextBtn || !card.contains(nextBtn)) {
      focusedIdx = -1;
      applyTraceStyles();
    }
  };

  card.addEventListener("pointerover", onPointerOver);
  card.addEventListener("pointerout", onPointerOut);
  card.addEventListener("focusin", onFocusIn);
  card.addEventListener("focusout", onFocusOut);

  const onVisibilityChange = () => {
    if (shouldRun()) ensureLoop();
    else stopLoop();
  };
  document.addEventListener("visibilitychange", onVisibilityChange);

  const onMotionChange = (e) => {
    reducedMotion = e.matches;
    if (reducedMotion) {
      stopLoop();
      drawAnims.clear();
      clearAllPacketsAndPulses();
      applyTraceStyles();
    } else {
      ensureLoop();
    }
  };
  if (motionQuery && motionQuery.addEventListener) {
    motionQuery.addEventListener("change", onMotionChange);
  }

  const onResize = () => computeRoutes();
  window.addEventListener("resize", onResize);

  const resizeObserver = typeof ResizeObserver === "function"
    ? new ResizeObserver(() => computeRoutes())
    : null;
  if (resizeObserver) resizeObserver.observe(stage);

  const intersectionObserver = typeof IntersectionObserver === "function"
    ? new IntersectionObserver((entries) => {
        for (const entry of entries) {
          isVisible = entry.isIntersecting;
        }
        if (shouldRun()) ensureLoop();
        else stopLoop();
      }, { threshold: 0.01 })
    : null;
  if (intersectionObserver) intersectionObserver.observe(card);

  const mutationObserver = new MutationObserver(() => {
    if (isInternal || disposed) return;
    syncConnectionChanges();
    applyTraceStyles();
  });
  mutationObserver.observe(card, {
    subtree: true,
    attributes: true,
    attributeFilter: ["data-connected", "d", "viewBox", "stroke-dasharray", "stroke-dashoffset"],
  });

  // Initial measurement and staggered start
  computeRoutes();
  const initNow = performance.now();
  getButtons().forEach((btn, idx) => {
    if (btn.getAttribute("data-connected") === "true") {
      nextSpawn[idx] = initNow + 300 + idx * 380;
    }
  });
  if (document.fonts && document.fonts.ready) {
    document.fonts.ready.then(() => {
      if (!disposed) computeRoutes();
    });
  }
  ensureLoop();

  return () => {
    disposed = true;
    stopLoop();
    clearAllPacketsAndPulses();
    drawAnims.clear();
    card.removeEventListener("pointerover", onPointerOver);
    card.removeEventListener("pointerout", onPointerOut);
    card.removeEventListener("focusin", onFocusIn);
    card.removeEventListener("focusout", onFocusOut);
    document.removeEventListener("visibilitychange", onVisibilityChange);
    window.removeEventListener("resize", onResize);
    if (motionQuery && motionQuery.removeEventListener) {
      motionQuery.removeEventListener("change", onMotionChange);
    }
    if (resizeObserver) resizeObserver.disconnect();
    if (intersectionObserver) intersectionObserver.disconnect();
    mutationObserver.disconnect();
  };
})();`, cardID)
}
