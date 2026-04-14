"use client";

import { useEffect, useMemo, useState } from "react";

type FlowStep = {
  id: string;
  action: string;
  message?: string;
  file?: string;
  digits?: number;
  timeout_ms?: number;
  duration_ms?: number;
  route_map?: Record<string, string>;
  default_route?: string;
};

type FlowDefinition = {
  id: string;
  name: string;
  description: string;
  steps: FlowStep[];
};

type TraceEntry = {
  at: string;
  type: string;
  action: string;
  step: number;
  code_path: string;
  message: string;
  payload?: Record<string, unknown>;
};

type CallSnapshot = {
  id: string;
  flow_id: string;
  from: string;
  to: string;
  state: string;
  created_at: string;
  updated_at: string;
  context: Record<string, unknown>;
  step: number;
  current_action: string;
  trace: TraceEntry[];
};

type EventMessage = {
  id: string;
  type: string;
  call_id: string;
  flow_id: string;
  call_state: string;
  step: number;
  action: string;
  code_path: string;
  message: string;
  occurred_at: string;
  payload?: Record<string, unknown>;
};

type HealthSnapshot = {
  queue_depth: number;
  queue_capacity: number;
  active_workers: number;
  max_workers: number;
  active_calls: number;
  total_events: number;
  dropped_events: number;
  cleanup_ttl_sec: number;
};

const backendUrl =
  process.env.NEXT_PUBLIC_API_URL ||
  process.env.NEXT_PUBLIC_BACKEND_URL ||
  "http://localhost:8080";

const seedFlow = JSON.stringify(
  {
    id: "ivr_custom",
    name: "Custom IVR",
    description: "Editable flow from the dashboard.",
    steps: [
      { id: "answer", action: "answer" },
      {
        id: "welcome",
        action: "play",
        message: "This custom flow was saved from the dashboard editor.",
        duration_ms: 1400,
      },
      { id: "gather", action: "gather", digits: 1, timeout_ms: 12000 },
      {
        id: "route",
        action: "route",
        route_map: { "1": "demo_sales", "2": "demo_support" },
        default_route: "fallback_operator",
      },
      {
        id: "announce",
        action: "play",
        message: "Custom route decided: {{route_target}}.",
        duration_ms: 1200,
      },
      { id: "hangup", action: "hangup" },
    ],
  },
  null,
  2
);

export default function Home() {
  const [phone, setPhone] = useState("+251911223344");
  const [verificationCode, setVerificationCode] = useState("");
  const [selectedFlowId, setSelectedFlowId] = useState("ivr_main");
  const [customFlowJSON, setCustomFlowJSON] = useState(seedFlow);
  const [message, setMessage] = useState("Engine idle. Start a call to watch step execution.");
  const [health, setHealth] = useState<HealthSnapshot | null>(null);
  const [flows, setFlows] = useState<FlowDefinition[]>([]);
  const [calls, setCalls] = useState<CallSnapshot[]>([]);
  const [events, setEvents] = useState<EventMessage[]>([]);
  const [selectedCallId, setSelectedCallId] = useState<string>("");
  const [isBusy, setIsBusy] = useState(false);

  const selectedCall = useMemo(
    () => calls.find((call) => call.id === selectedCallId) || calls[0] || null,
    [calls, selectedCallId]
  );

  useEffect(() => {
    void loadSystemState();
  }, []);

  useEffect(() => {
    const eventSource = new EventSource(`${backendUrl}/events/stream`);

    eventSource.onmessage = (event) => {
      const parsed: EventMessage = JSON.parse(event.data);

      setEvents((current) => [parsed, ...current].slice(0, 80));
      void refreshCall(parsed.call_id);
      void refreshHealth();
    };

    eventSource.onerror = () => {
      setMessage("Event stream disconnected. The page will keep retrying automatically.");
    };

    return () => eventSource.close();
  }, []);

  async function loadSystemState() {
    try {
      const res = await fetch(`${backendUrl}/system/state`);
      const data = await res.json();

      setHealth(data.health);
      setFlows(data.flows || []);
      setCalls(data.calls || []);

      if (!selectedCallId && data.calls?.length) {
        setSelectedCallId(data.calls[0].id);
      }
    } catch (error) {
      console.error(error);
      setMessage("Could not load backend state. Check whether the Go service is running.");
    }
  }

  async function refreshHealth() {
    try {
      const res = await fetch(`${backendUrl}/system/state`);
      const data = await res.json();
      setHealth(data.health);
    } catch (error) {
      console.error(error);
    }
  }

  async function refreshCall(callId: string) {
    try {
      const res = await fetch(`${backendUrl}/calls/${callId}`);
      if (!res.ok) return;

      const call: CallSnapshot = await res.json();
      setCalls((current) => {
        const next = [...current];
        const index = next.findIndex((item) => item.id === call.id);

        if (index >= 0) {
          next[index] = call;
        } else {
          next.unshift(call);
        }

        next.sort(
          (left, right) =>
            new Date(right.created_at).getTime() - new Date(left.created_at).getTime()
        );

        return next.slice(0, 12);
      });

      setSelectedCallId((current) => current || call.id);
    } catch (error) {
      console.error(error);
    }
  }

  async function startFlowCall() {
    setIsBusy(true);

    try {
      const res = await fetch(`${backendUrl}/calls`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          flow_id: selectedFlowId,
          from: "dashboard",
          to: phone || "lab-endpoint",
          context: {
            phone,
            route_target: "unset",
          },
        }),
      });

      const data = await res.json();
      if (!res.ok) {
        setMessage(data.message || "Failed to queue call.");
        return;
      }

      const call: CallSnapshot = data.call;
      setSelectedCallId(call.id);
      await refreshCall(call.id);
      setMessage(`Call ${call.id} queued. Watch the trace panel as the engine walks the flow.`);
    } catch (error) {
      console.error(error);
      setMessage("Could not reach the backend call API.");
    } finally {
      setIsBusy(false);
    }
  }

  async function triggerOTPCall() {
    setIsBusy(true);

    try {
      const res = await fetch(`${backendUrl}/generate-otp`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ phone }),
      });

      const data = await res.json();
      if (!res.ok) {
        setMessage(data.message || "Failed to queue OTP call.");
        return;
      }

      const call: CallSnapshot = data.call;
      setSelectedCallId(call.id);
      await refreshCall(call.id);
      setMessage(`OTP flow started for ${phone}. The event stream now shows the backend action order.`);
    } catch (error) {
      console.error(error);
      setMessage("Could not queue the OTP delivery flow.");
    } finally {
      setIsBusy(false);
    }
  }

  async function verifyOTP() {
    setIsBusy(true);

    try {
      const res = await fetch(`${backendUrl}/verify-otp`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ phone, code: verificationCode }),
      });

      const data = await res.json();
      setMessage(data.message || (res.ok ? "OTP verified." : "OTP verification failed."));
    } catch (error) {
      console.error(error);
      setMessage("Could not reach the OTP verification endpoint.");
    } finally {
      setIsBusy(false);
    }
  }

  async function sendDigit(digit: string) {
    if (!selectedCall) return;

    try {
      const res = await fetch(`${backendUrl}/webhook/call-event`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          event: "dtmf",
          digit,
          call_id: selectedCall.id,
        }),
      });

      const data = await res.json();
      setMessage(data.message || `Digit ${digit} sent.`);
    } catch (error) {
      console.error(error);
      setMessage("Failed to inject DTMF into the selected call.");
    }
  }

  async function saveCustomFlow() {
    setIsBusy(true);

    try {
      const parsed = JSON.parse(customFlowJSON) as FlowDefinition;

      const res = await fetch(`${backendUrl}/flows`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(parsed),
      });

      const data = await res.json();
      if (!res.ok) {
        setMessage(data.message || "Flow save failed.");
        return;
      }

      await loadSystemState();
      setSelectedFlowId(parsed.id);
      setMessage(`Flow ${parsed.id} saved. You can trigger it from the execution panel now.`);
    } catch (error) {
      console.error(error);
      setMessage("Flow JSON is invalid. Fix the editor content and save again.");
    } finally {
      setIsBusy(false);
    }
  }

  return (
    <main className="shell">
      <section className="hero">
        <div>
          <p className="eyebrow">Telecom Execution Engine</p>
          <h1>See the dialplan think, step by step.</h1>
          <p className="heroCopy">
            Each click starts a real in-memory call session, routes through a flow, emits events,
            waits for DTMF, and shows the exact backend code path responsible for the state change.
          </p>
        </div>
        <div className="heroSignal">
          <span className="signalDot" />
          <strong>{selectedCall?.state || "idle"}</strong>
          <span>{selectedCall ? selectedCall.id : "no active call selected"}</span>
        </div>
      </section>

      <section className="grid">
        <div className="card">
          <h2>Execution Controls</h2>
          <label className="field">
            <span>Destination / lab number</span>
            <input value={phone} onChange={(e) => setPhone(e.target.value)} placeholder="+251..." />
          </label>

          <label className="field">
            <span>Flow</span>
            <select value={selectedFlowId} onChange={(e) => setSelectedFlowId(e.target.value)}>
              {flows.map((flow) => (
                <option key={flow.id} value={flow.id}>
                  {flow.id}
                </option>
              ))}
            </select>
          </label>

          <div className="buttonRow">
            <button onClick={startFlowCall} disabled={isBusy}>
              Trigger Call Flow
            </button>
            <button className="secondary" onClick={triggerOTPCall} disabled={isBusy}>
              Trigger OTP Call
            </button>
          </div>

          <label className="field">
            <span>OTP verification</span>
            <input
              value={verificationCode}
              onChange={(e) => setVerificationCode(e.target.value)}
              placeholder="Enter code after OTP flow"
            />
          </label>

          <button className="ghost" onClick={verifyOTP} disabled={isBusy}>
            Verify OTP
          </button>

          <p className="message">{message}</p>
        </div>

        <div className="card">
          <h2>System Health</h2>
          <div className="metricGrid">
            <Metric label="Queue" value={health ? `${health.queue_depth}/${health.queue_capacity}` : "-"} />
            <Metric label="Workers" value={health ? `${health.active_workers}/${health.max_workers}` : "-"} />
            <Metric label="Calls" value={health ? String(health.active_calls) : "-"} />
            <Metric label="Events" value={health ? String(health.total_events) : "-"} />
            <Metric label="Dropped" value={health ? String(health.dropped_events) : "-"} />
            <Metric label="TTL" value={health ? `${health.cleanup_ttl_sec}s` : "-"} />
          </div>
          <p className="supportText">
            Queue depth, worker pressure, dropped events, and TTL cleanup map directly to the
            overload and leak problems you called out.
          </p>
        </div>

        <div className="card wide">
          <div className="panelHeader">
            <h2>Live Call Lens</h2>
            <select
              value={selectedCall?.id || ""}
              onChange={(e) => setSelectedCallId(e.target.value)}
            >
              {calls.length === 0 && <option value="">No calls yet</option>}
              {calls.map((call) => (
                <option key={call.id} value={call.id}>
                  {call.id} · {call.flow_id}
                </option>
              ))}
            </select>
          </div>

          {selectedCall ? (
            <>
              <div className="callSummary">
                <Metric label="State" value={selectedCall.state} />
                <Metric label="Current Action" value={selectedCall.current_action || "idle"} />
                <Metric label="Step" value={String(selectedCall.step)} />
                <Metric label="Flow" value={selectedCall.flow_id} />
              </div>

              <div className="traceBox">
                {selectedCall.trace.length === 0 && <p>No trace yet.</p>}
                {selectedCall.trace
                  .slice()
                  .reverse()
                  .map((entry, index) => (
                    <article key={`${entry.at}-${index}`} className="traceItem">
                      <div className="traceMeta">
                        <span>{formatTime(entry.at)}</span>
                        <span>{entry.type}</span>
                        <span>step {entry.step}</span>
                      </div>
                      <strong>{entry.message}</strong>
                      <code>{entry.code_path}</code>
                    </article>
                  ))}
              </div>

              {selectedCall.state === "waiting_for_input" && (
                <div className="dtmfPad">
                  <span>Webhook / DTMF injection</span>
                  <div className="digitRow">
                    {["1", "2", "3", "9"].map((digit) => (
                      <button key={digit} className="digit" onClick={() => sendDigit(digit)}>
                        Send {digit}
                      </button>
                    ))}
                  </div>
                </div>
              )}
            </>
          ) : (
            <p className="supportText">Start a call to populate the engine trace.</p>
          )}
        </div>

        <div className="card wide">
          <div className="panelHeader">
            <h2>Flow Registry</h2>
            <span>{flows.length} loaded</span>
          </div>
          <div className="flowList">
            {flows.map((flow) => (
              <article key={flow.id} className="flowCard">
                <div className="flowTop">
                  <strong>{flow.id}</strong>
                  <span>{flow.steps.length} steps</span>
                </div>
                <p>{flow.description}</p>
                <div className="stepPills">
                  {flow.steps.map((step) => (
                    <span key={step.id}>
                      {step.id}: {step.action}
                    </span>
                  ))}
                </div>
              </article>
            ))}
          </div>
        </div>

        <div className="card wide">
          <div className="panelHeader">
            <h2>Dynamic Flow Editor</h2>
            <button className="secondary" onClick={saveCustomFlow} disabled={isBusy}>
              Save Flow
            </button>
          </div>
          <textarea
            className="editor"
            value={customFlowJSON}
            onChange={(e) => setCustomFlowJSON(e.target.value)}
          />
        </div>

        <div className="card wide">
          <h2>Live Event Stream</h2>
          <div className="eventList">
            {events.length === 0 && <p>No events yet.</p>}
            {events.map((event) => (
              <article key={event.id} className="eventItem">
                <div className="traceMeta">
                  <span>{formatTime(event.occurred_at)}</span>
                  <span>{event.type}</span>
                  <span>{event.call_id}</span>
                </div>
                <strong>{event.message}</strong>
                <code>{event.code_path}</code>
              </article>
            ))}
          </div>
        </div>
      </section>
    </main>
  );
}

function Metric({ label, value }: { label: string; value: string }) {
  return (
    <div className="metric">
      <span>{label}</span>
      <strong>{value}</strong>
    </div>
  );
}

function formatTime(value: string) {
  return new Date(value).toLocaleTimeString([], {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
}
