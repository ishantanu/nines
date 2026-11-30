import { useId, useRef, useState } from "react";
import { GripVertical, Plus, Zap } from "lucide-react";
import {
  stepKind,
  stepKinds,
  stepLabels,
  stepSummary,
  triggerKind,
  triggerLabels,
  type StepKind,
  type WorkflowResource,
  type WorkflowStep,
} from "@/lib/automation";

// A workflow drawn like the service dependency map: the trigger, then each
// step as a box, joined by arrows in the order they run. Steps that depend
// on an earlier step's outcome get a dashed arc with the condition.
//
// The flow runs top to bottom, so it fits the editor at any width. Drag a
// box up or down to move the step; drag a step type from the palette onto
// the canvas to insert it there. Without a pointer: focus a step and press
// Up or Down to move it, or activate a palette button to add one at the
// end.

const NODE_W = 300;
const NODE_H = 88;
const GAP = 32;
const SLOT = NODE_H + GAP;
const TOP = 20;
const LEFT = 20;
const y = (row: number) => TOP + row * SLOT;

type Drag =
  | { kind: "move"; id: string; pointer: number; startY: number; dy: number }
  | {
      kind: "add";
      step: StepKind;
      pointer: number;
      clientX: number;
      clientY: number;
    };

export function WorkflowCanvas({
  value,
  selected,
  disabled,
  onSelect,
  onStepsChange,
  onAdd,
}: {
  value: WorkflowResource;
  selected: string;
  disabled: boolean;
  onSelect: (id: string) => void;
  onStepsChange: (steps: WorkflowStep[], status: string) => void;
  onAdd: (kind: StepKind, at: number) => void;
}) {
  const id = useId();
  const canvas = useRef<HTMLDivElement>(null);
  // A palette drop adds the step; the click that follows the pointer-up
  // must not add it again.
  const dropped = useRef(false);
  const [drag, setDrag] = useState<Drag | null>(null);
  const [status, setStatus] = useState("");
  const steps = value.spec.steps;
  const trigger = triggerKind(value.spec.trigger);

  // The slot a pointer is over: 0 is before the first step.
  function slotAt(clientY: number): number {
    const box = canvas.current!.getBoundingClientRect();
    const local = clientY - box.top + canvas.current!.scrollTop;
    return Math.max(
      0,
      Math.min(steps.length, Math.round((local - y(1)) / SLOT)),
    );
  }
  function overCanvas(clientX: number, clientY: number) {
    const box = canvas.current?.getBoundingClientRect();
    return (
      !!box &&
      clientX >= box.left &&
      clientX <= box.right &&
      clientY >= box.top &&
      clientY <= box.bottom
    );
  }
  function move(stepId: string, to: number) {
    const from = steps.findIndex((s) => s.id === stepId);
    if (from < 0 || to === from) return;
    const next = [...steps];
    const [moved] = next.splice(from, 1);
    next.splice(to, 0, moved);
    const message = `Moved ${stepId} to position ${to + 1} of ${steps.length}.`;
    setStatus(message);
    onStepsChange(next, message);
  }

  const order = steps.map((s) => s.id);
  let dropSlot: number | null = null;
  if (drag?.kind === "move" && Math.abs(drag.dy) > 4) {
    const from = order.indexOf(drag.id);
    dropSlot = Math.max(
      0,
      Math.min(steps.length - 1, from + Math.round(drag.dy / SLOT)),
    );
  }
  if (drag?.kind === "add" && overCanvas(drag.clientX, drag.clientY))
    dropSlot = slotAt(drag.clientY);

  const width = LEFT + NODE_W + 140;
  const height = y(steps.length + 1) - GAP + TOP;
  const center = LEFT + NODE_W / 2;

  return (
    <div className="min-w-0 space-y-3">
      <p id={`${id}-help`} className="text-xs text-muted-foreground">
        Drag a step up or down to move it, or drag a step type from below onto
        the canvas. With the keyboard, focus a step and press Up or Down to move
        it. Select a box to edit it.
      </p>
      <div
        ref={canvas}
        role="region"
        aria-label="Workflow canvas"
        tabIndex={0}
        className="max-w-full overflow-x-auto rounded-md border bg-muted/30 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
      >
        <div className="relative" style={{ width, height }}>
          <svg
            className="pointer-events-none absolute inset-0 size-full"
            aria-hidden="true"
          >
            <defs>
              <marker
                id={`${id}-arrow`}
                markerWidth="8"
                markerHeight="8"
                refX="7"
                refY="4"
                orient="auto"
              >
                <path d="M0,0 L8,4 L0,8" fill="var(--muted-foreground)" />
              </marker>
            </defs>
            {steps.map((_, n) => (
              <path
                key={`edge-${n}`}
                d={`M${center},${y(n) + NODE_H} L${center},${y(n + 1) - 2}`}
                stroke="var(--muted-foreground)"
                strokeWidth={2}
                fill="none"
                markerEnd={`url(#${id}-arrow)`}
              />
            ))}
            {steps.map((s, n) => {
              if (!s.if) return null;
              const from = order.indexOf(s.if.step);
              if (from < 0) return null;
              const right = LEFT + NODE_W;
              const a = y(from + 1) + NODE_H / 2;
              const b = y(n + 1) + NODE_H / 2;
              const depth = 40 + Math.min(60, (n - from) * 12);
              return (
                <g key={`if-${s.id}`}>
                  <path
                    d={`M${right},${a} C${right + depth},${a} ${right + depth},${b} ${right + 2},${b}`}
                    stroke="var(--primary)"
                    strokeWidth={2}
                    strokeDasharray="5 4"
                    fill="none"
                    markerEnd={`url(#${id}-arrow)`}
                  />
                  <text
                    x={right + depth * 0.75 + 4}
                    y={(a + b) / 2 + 4}
                    textAnchor="start"
                    className="fill-muted-foreground text-[11px]"
                  >
                    if {s.if.outcome}
                  </text>
                </g>
              );
            })}
            {dropSlot !== null ? (
              <line
                x1={LEFT - 8}
                x2={LEFT + NODE_W + 8}
                y1={y(dropSlot + 1) - GAP / 2}
                y2={y(dropSlot + 1) - GAP / 2}
                stroke="var(--primary)"
                strokeWidth={3}
              />
            ) : null}
          </svg>

          <button
            type="button"
            data-workflow-node="trigger"
            className={`absolute flex flex-col items-start gap-1 rounded-md border bg-card p-3 text-left shadow-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring ${selected === "" ? "border-primary ring-1 ring-primary" : "border-input"}`}
            style={{ left: LEFT, top: y(0), width: NODE_W, height: NODE_H }}
            aria-pressed={selected === ""}
            onClick={() => onSelect("")}
          >
            <span className="flex items-center gap-1 text-xs text-muted-foreground">
              <Zap className="size-3" aria-hidden="true" />
              When
            </span>
            <span className="line-clamp-2 text-sm font-medium">
              {trigger ? triggerLabels[trigger] : "Choose a trigger"}
            </span>
          </button>

          {steps.map((s, n) => {
            const kind = stepKind(s);
            const offset =
              drag?.kind === "move" && drag.id === s.id ? drag.dy : 0;
            return (
              <button
                key={s.id}
                type="button"
                data-workflow-node={s.id}
                aria-label={`Step ${n + 1} of ${steps.length}: ${kind ? stepLabels[kind] : s.id}. ${stepSummary(s)}`}
                aria-describedby={`${id}-help`}
                aria-pressed={selected === s.id}
                className={`absolute flex touch-none flex-col items-start gap-1 rounded-md border bg-card p-3 text-left shadow-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring ${selected === s.id ? "border-primary ring-1 ring-primary" : "border-input"} ${offset ? "z-10 opacity-90 shadow-md" : ""}`}
                style={{
                  left: LEFT,
                  top: y(n + 1) + offset,
                  width: NODE_W,
                  height: NODE_H,
                }}
                onClick={() => onSelect(s.id)}
                onPointerDown={(e) => {
                  if (disabled || e.button !== 0) return;
                  e.currentTarget.setPointerCapture(e.pointerId);
                  setDrag({
                    kind: "move",
                    id: s.id,
                    pointer: e.pointerId,
                    startY: e.clientY,
                    dy: 0,
                  });
                }}
                onPointerMove={(e) => {
                  if (drag?.kind === "move" && drag.pointer === e.pointerId)
                    setDrag({ ...drag, dy: e.clientY - drag.startY });
                }}
                onPointerUp={(e) => {
                  if (drag?.kind !== "move" || drag.pointer !== e.pointerId)
                    return;
                  if (Math.abs(drag.dy) > 4 && dropSlot !== null)
                    move(drag.id, dropSlot);
                  setDrag(null);
                }}
                onPointerCancel={() => setDrag(null)}
                onLostPointerCapture={() =>
                  setDrag((d) => (d?.kind === "move" ? null : d))
                }
                onKeyDown={(e) => {
                  if (disabled) return;
                  if (e.key === "ArrowUp" && n > 0) {
                    e.preventDefault();
                    move(s.id, n - 1);
                  } else if (e.key === "ArrowDown" && n < steps.length - 1) {
                    e.preventDefault();
                    move(s.id, n + 1);
                  }
                }}
              >
                <span className="flex items-center gap-1 text-xs text-muted-foreground">
                  <GripVertical className="size-3" aria-hidden="true" />
                  {n + 1}. {kind ? stepLabels[kind] : "Step"}
                </span>
                <span className="line-clamp-2 text-sm">{stepSummary(s)}</span>
              </button>
            );
          })}
        </div>
      </div>
      <p role="status" aria-live="polite" className="sr-only">
        {status}
      </p>

      <div
        role="group"
        aria-label="Add a step"
        className="flex flex-wrap items-center gap-2"
      >
        <span className="text-xs text-muted-foreground">Add a step:</span>
        {stepKinds.map((k) => (
          <button
            key={k}
            type="button"
            disabled={disabled || steps.length >= 20}
            className="inline-flex touch-none items-center gap-1 rounded-md border border-input bg-card px-3 py-1.5 text-sm shadow-sm hover:bg-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring disabled:opacity-50"
            onPointerDown={(e) => {
              if (e.button !== 0) return;
              e.currentTarget.setPointerCapture(e.pointerId);
              setDrag({
                kind: "add",
                step: k,
                pointer: e.pointerId,
                clientX: e.clientX,
                clientY: e.clientY,
              });
            }}
            onPointerMove={(e) => {
              if (drag?.kind === "add" && drag.pointer === e.pointerId)
                setDrag({ ...drag, clientX: e.clientX, clientY: e.clientY });
            }}
            onPointerUp={(e) => {
              if (drag?.kind !== "add" || drag.pointer !== e.pointerId) return;
              const onCanvas = overCanvas(e.clientX, e.clientY);
              setDrag(null);
              if (onCanvas) {
                const at = slotAt(e.clientY);
                dropped.current = true;
                onAdd(k, at);
                setStatus(`Added ${stepLabels[k]} at position ${at + 1}.`);
              }
            }}
            onPointerCancel={() => setDrag(null)}
            onClick={() => {
              if (dropped.current) {
                dropped.current = false;
                return;
              }
              onAdd(k, steps.length);
              setStatus(`Added ${stepLabels[k]} at the end.`);
            }}
          >
            <Plus className="size-4" aria-hidden="true" />
            {stepLabels[k]}
          </button>
        ))}
      </div>
      {drag?.kind === "add" ? (
        <div
          aria-hidden="true"
          className="pointer-events-none fixed z-50 rounded-md border border-primary bg-card px-3 py-1.5 text-sm shadow-md"
          style={{ left: drag.clientX + 8, top: drag.clientY + 8 }}
        >
          {stepLabels[drag.step]}
        </div>
      ) : null}
    </div>
  );
}
