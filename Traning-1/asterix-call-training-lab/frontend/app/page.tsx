"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import { Canvas } from "@react-three/fiber";
import { RoundedBox } from "@react-three/drei";

// ============================================================================
// TYPES
// ============================================================================

type CallEvent = {
  id: string;
  call_id: string;
  type: string;
  message: string;
  digit?: string;
  occurred_at: string;
  payload?: Record<string, unknown>;
};

type CallSnapshot = {
  id: string;
  channel_id: string;
  from: string;
  to: string;
  state: string;
  created_at: string;
  updated_at: string;
  mode: string;
  last_digit?: string;
  events: CallEvent[];
};

type SystemState = {
  health?: { active_calls: number; subscribers: number };
  calls?: CallSnapshot[];
};

// ============================================================================
// CONSTANTS
// ============================================================================

const BACKEND_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8081";
const KEYPAD = ["1", "2", "3", "4", "5", "6", "7", "8", "9", "*", "0", "#"];
const POLL_INTERVAL = 3000;

// Default numbers
const CALLER_NUMBER = "100";  // Extension 100
const RECEIVER_NUMBER = "200"; // Extension 200


// ============================================================================
// MAIN COMPONENT
// ============================================================================

export default function Home() {
  // State
  const [callerNumber, setCallerNumber] = useState(CALLER_NUMBER);
  const [receiverNumber, setReceiverNumber] = useState(RECEIVER_NUMBER);
  const [calls, setCalls] = useState<CallSnapshot[]>([]);
  const [selectedCallId, setSelectedCallId] = useState("");
  const [systemOnline, setSystemOnline] = useState(false);
  const [asteriskConnected, setAsteriskConnected] = useState(false);
  const [isBusy, setIsBusy] = useState(false);
  const [message, setMessage] = useState("Ready");
  const [clock, setClock] = useState("");
  const [hasMounted, setHasMounted] = useState(false);
  const [callDuration, setCallDuration] = useState(0);
  const [durationInterval, setDurationInterval] = useState<NodeJS.Timeout | null>(null);

  // Find caller and receiver calls
  const callerCall = useMemo(
    () => calls.find((c) => c.from === CALLER_NUMBER || c.to === CALLER_NUMBER) || null,
    [calls]
  );

  const receiverCall = useMemo(
    () => calls.find((c) => c.from === RECEIVER_NUMBER || c.to === RECEIVER_NUMBER) || null,
    [calls]
  );

  const selectedCall = useMemo(
    () => calls.find((call) => call.id === selectedCallId) || calls[0] || null,
    [calls, selectedCallId]
  );

  // ==========================================================================
  // EFFECTS
  // ==========================================================================

  useEffect(() => {
    if (durationInterval) {
      clearInterval(durationInterval);
      setDurationInterval(null);
    }

    const activeStates = ["answered", "prompting", "waiting_input", "processing"];
    if (selectedCall && activeStates.includes(selectedCall.state)) {
      const interval = setInterval(() => setCallDuration((prev) => prev + 1), 1000);
      setDurationInterval(interval);
    } else {
      setCallDuration(0);
    }

    return () => {
      if (durationInterval) clearInterval(durationInterval);
    };
  }, [selectedCall?.state, selectedCall?.id]);

  const loadSystemState = useCallback(async () => {
    try {
      const healthRes = await fetch(`${BACKEND_URL}/health`, { cache: "no-store" });
      if (!healthRes.ok) {
        setSystemOnline(false);
        setAsteriskConnected(false);
        setMessage("Backend unavailable");
        return;
      }

      const healthData = await healthRes.json();
      setSystemOnline(true);
      setAsteriskConnected(healthData.asterisk === "connected");

      const stateRes = await fetch(`${BACKEND_URL}/system/state`, { cache: "no-store" });
      if (!stateRes.ok) return;

      const stateData: SystemState = await stateRes.json();
      const nextCalls = stateData.calls || [];
const uniqueCalls = nextCalls.filter((call, index, self) => 
    index === self.findIndex(c => c.channel_id?.split('.')[0] === call.channel_id?.split('.')[0])
);
setCalls(uniqueCalls);
      setSelectedCallId((current) => {
        if (!nextCalls.length) return "";
        if (current && nextCalls.some((call) => call.id === current)) return current;
        return nextCalls[0]?.id || "";
      });
    } catch {
      setSystemOnline(false);
      setAsteriskConnected(false);
      setMessage(`Cannot reach ${BACKEND_URL}`);
    }
  }, []);

  const refreshCall = useCallback(async (callId: string) => {
    try {
      const res = await fetch(`${BACKEND_URL}/calls/${callId}`, { cache: "no-store" });
      if (!res.ok) {
        await loadSystemState();
        return;
      }

      const call: CallSnapshot = await res.json();
      setCalls((current) => {
        const withoutCurrent = current.filter((item) => item.id !== call.id);
        return [call, ...withoutCurrent].sort(
          (a, b) => new Date(b.updated_at).getTime() - new Date(a.updated_at).getTime()
        );
      });
      setSystemOnline(true);
    } catch {
      setSystemOnline(false);
    }
  }, [loadSystemState]);

  useEffect(() => setHasMounted(true), []);

  useEffect(() => {
    if (!hasMounted) return;
    const update = () => setClock(formatClock(new Date()));
    update();
    const timer = setInterval(update, 1000);
    return () => clearInterval(timer);
  }, [hasMounted]);

  useEffect(() => {
    loadSystemState();
    const poller = setInterval(() => loadSystemState(), POLL_INTERVAL);
    return () => clearInterval(poller);
  }, [loadSystemState]);

  // ==========================================================================
  // ACTIONS
  // ==========================================================================

  async function createCall() {
    setIsBusy(true);
    try {
      const res = await fetch(`${BACKEND_URL}/calls/originate`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ from: callerNumber, to: receiverNumber }),
      });
      const data = await res.json();
      if (!res.ok) {
        setMessage(data.message || "Call failed");
        return;
      }
      setMessage(`📞 Calling ${receiverNumber}...`);
      await loadSystemState();
    } catch {
      setSystemOnline(false);
      setMessage("Network error");
    } finally {
      setIsBusy(false);
    }
  }

  async function answerCall(callId?: string) {
    const id = callId || receiverCall?.id;
    if (!id) return;
    try {
      const res = await fetch(`${BACKEND_URL}/calls/${id}/answer`, { method: "POST" });
      const data = await res.json();
      if (!res.ok) {
        setMessage(data.message || "Cannot answer");
        return;
      }
      await refreshCall(id);
      setMessage("Answered");
    } catch {
      setSystemOnline(false);
      setMessage("Answer failed");
    }
  }

  async function hangupCall(callId?: string) {
    const id = callId || selectedCall?.id;
    if (!id) return;
    try {
      const res = await fetch(`${BACKEND_URL}/calls/${id}/hangup`, { method: "POST" });
      const data = await res.json();
      if (!res.ok) {
        setMessage(data.message || "Cannot hang up");
        return;
      }
      await loadSystemState();
      setMessage("Call ended");
      setCallDuration(0);
    } catch {
      setSystemOnline(false);
      setMessage("Hangup failed");
    }
  }

  async function sendDigit(digit: string, callId?: string) {
    const id = callId || selectedCall?.id;
    if (!id) return;
    try {
      const res = await fetch(`${BACKEND_URL}/calls/${id}/dtmf`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ digit }),
      });
      const data = await res.json();
      if (!res.ok) {
        setMessage(data.message || "DTMF rejected");
        return;
      }
      await refreshCall(id);
      setMessage(`Sent ${digit}`);
    } catch {
      setSystemOnline(false);
      setMessage("DTMF failed");
    }
  }

  // ==========================================================================
  // RENDER HELPERS
  // ==========================================================================

  const displayClock = hasMounted ? clock : "--:--";
  const formatDuration = (s: number) => {
    const m = Math.floor(s / 60);
    const sec = s % 60;
    return `${m}:${sec.toString().padStart(2, '0')}`;
  };

  // ==========================================================================
  // RENDER
  // ==========================================================================

  return (
    <div className="app">
      {/* LEFT: CALLER PHONE */}
      <PhonePanel
        title="CALLER"
        number={callerNumber}
        setNumber={setCallerNumber}
        call={callerCall}
        displayClock={displayClock}
        systemOnline={systemOnline}
        asteriskConnected={asteriskConnected}
        callDuration={callDuration}
        isBusy={isBusy}
        message={message}
        onCreateCall={createCall}
        onAnswer={() => answerCall(callerCall?.id)}
        onHangup={() => hangupCall(callerCall?.id)}
        onSendDigit={(d) => sendDigit(d, callerCall?.id)}
        canAnswer={callerCall?.state === "ringing"}
        canSendDigits={!!callerCall && ["waiting_input", "processing"].includes(callerCall.state)}
        isCallActive={!!callerCall && !["ended", "idle", "ringing"].includes(callerCall.state)}
      />

      {/* RIGHT: RECEIVER PHONE */}
      <PhonePanel
        title="RECEIVER"
        number={receiverNumber}
        setNumber={setReceiverNumber}
        call={receiverCall}
        displayClock={displayClock}
        systemOnline={systemOnline}
        asteriskConnected={asteriskConnected}
        callDuration={callDuration}
        isBusy={isBusy}
        message={message}
        onCreateCall={undefined}
        onAnswer={() => answerCall(receiverCall?.id)}
        onHangup={() => hangupCall(receiverCall?.id)}
        onSendDigit={(d) => sendDigit(d, receiverCall?.id)}
        canAnswer={receiverCall?.state === "ringing"}
        canSendDigits={!!receiverCall && ["waiting_input", "processing"].includes(receiverCall.state)}
        isCallActive={!!receiverCall && !["ended", "idle", "ringing"].includes(receiverCall.state)}
        isReceiver
      />

      {/* CENTER: HISTORY PANEL */}
      <div className="history-panel">
        <div className="history-header">
          <h2>History</h2>
          <span className="count">{calls.length}</span>
        </div>

        <div className="call-list">
          {calls.length === 0 && <p className="empty">No calls</p>}
          {calls.map((call) => (
            <div
              key={call.id}
              className={`call-item ${call.id === selectedCall?.id ? 'selected' : ''}`}
              onClick={() => setSelectedCallId(call.id)}
            >
              <div className="call-primary">
                <strong>{call.to}</strong>
                <span className="mode">{call.mode}</span>
              </div>
              <div className="call-secondary">
                <span className="state">{call.state}</span>
                <span className="time">{formatTime(call.created_at)}</span>
              </div>
              <div className="call-from">from: {call.from}</div>
            </div>
          ))}
        </div>

        <div className="events">
          <h3>Events</h3>
          {!selectedCall?.events?.length && <p className="empty">No events</p>}
          {(selectedCall?.events || []).map((e) => (
            <div key={e.id} className="event">
              <div className="event-header">
                <span className="type">{e.type}</span>
                <span className="time">{formatTime(e.occurred_at)}</span>
              </div>
              <p className="msg">{e.message}</p>
              {e.digit && <span className="digit">DTMF {e.digit}</span>}
            </div>
          ))}
        </div>
      </div>

      <style jsx global>{`
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', monospace; background: #000; }
        
        .app {
          display: flex;
          height: 100vh;
          background: #000;
          color: #fff;
        }

        .history-panel {
          width: 300px;
          background: #0a0a0a;
          border-left: 1px solid #222;
          padding: 24px 16px;
          overflow-y: auto;
        }

        .history-header {
          display: flex;
          justify-content: space-between;
          align-items: center;
          margin-bottom: 24px;
        }
        .history-header h2 { font-size: 16px; font-weight: 400; }
        .count { background: #222; padding: 4px 10px; border-radius: 20px; font-size: 12px; }

        .call-list { margin-bottom: 28px; }
        .empty { color: #555; text-align: center; padding: 20px; font-size: 13px; }

        .call-item {
          padding: 12px;
          border: 1px solid #222;
          border-radius: 10px;
          margin-bottom: 8px;
          cursor: pointer;
          transition: all 0.15s;
        }
        .call-item:hover { border-color: #444; }
        .call-item.selected { border-color: #fff; background: #111; }

        .call-primary {
          display: flex;
          justify-content: space-between;
          margin-bottom: 4px;
        }
        .mode {
          font-size: 9px;
          background: #222;
          padding: 2px 6px;
          border-radius: 8px;
          text-transform: uppercase;
        }
        .call-secondary {
          display: flex;
          justify-content: space-between;
          font-size: 11px;
          color: #888;
          margin-bottom: 2px;
        }
        .call-from {
          font-size: 10px;
          color: #666;
        }
        .state { text-transform: capitalize; }

        .events h3 { font-size: 13px; font-weight: 400; color: #888; margin-bottom: 14px; }
        .event {
          padding: 10px;
          background: #111;
          border: 1px solid #222;
          border-radius: 8px;
          margin-bottom: 6px;
        }
        .event-header {
          display: flex;
          justify-content: space-between;
          margin-bottom: 4px;
        }
        .type { font-size: 11px; font-weight: 500; color: #fff; }
        .time { font-size: 10px; color: #666; }
        .msg { font-size: 12px; color: #aaa; margin: 4px 0; }
        .digit {
          display: inline-block;
          background: #fff;
          color: #000;
          padding: 2px 8px;
          border-radius: 10px;
          font-size: 10px;
          margin-top: 4px;
        }
      `}</style>
    </div>
  );
}

// ============================================================================
// PHONE PANEL COMPONENT
// ============================================================================

function PhonePanel({
  title,
  number,
  setNumber,
  call,
  displayClock,
  systemOnline,
  asteriskConnected,
  callDuration,
  isBusy,
  message,
  onCreateCall,
  onAnswer,
  onHangup,
  onSendDigit,
  canAnswer,
  canSendDigits,
  isCallActive,
  isReceiver = false,
}: {
  title: string;
  number: string;
  setNumber: (n: string) => void;
  call: CallSnapshot | null;
  displayClock: string;
  systemOnline: boolean;
  asteriskConnected: boolean;
  callDuration: number;
  isBusy: boolean;
  message: string;
  onCreateCall?: () => void;
  onAnswer: () => void;
  onHangup: () => void;
  onSendDigit: (d: string) => void;
  canAnswer: boolean;
  canSendDigits: boolean;
  isCallActive: boolean;
  isReceiver?: boolean;
}) {
  const callState = call?.state || "idle";

  const formatDuration = (s: number) => {
    const m = Math.floor(s / 60);
    const sec = s % 60;
    return `${m}:${sec.toString().padStart(2, '0')}`;
  };

  return (
    <div className="phone-panel">
      <div className="phone-header">
        <span className="phone-title">{title}</span>
        <span className={`status ${systemOnline ? (asteriskConnected ? 'online' : 'backend') : 'offline'}`}>
          {systemOnline ? (asteriskConnected ? "● LIVE" : "○ LOCAL") : "○ OFFLINE"}
        </span>
      </div>

      <div className="phone-container">
        <div className="canvas-bg">
          <Canvas camera={{ position: [0, 0.3, 4.8], fov: 28 }}>
            <color attach="background" args={["#000"]} />
            <ambientLight intensity={0.8} />
            <directionalLight position={[4, 6, 5]} intensity={1.5} />
            <PhoneModel />
          </Canvas>
        </div>

        <div className="phone-overlay">
          <div className="status-bar">
            <span className="clock">{displayClock}</span>
            <span className="signal">📶</span>
          </div>

          {isCallActive && (
            <div className="screen active-call">
              <div className="avatar">{number?.[0] || "?"}</div>
              <h2>{number}</h2>
              <p className="state">{callState.replace(/_/g, " ")}</p>
              <p className="duration">{formatDuration(callDuration)}</p>
              {call?.last_digit && <p className="last-digit">Last: {call.last_digit}</p>}
            </div>
          )}

          {!isCallActive && !call && (
            <div className="screen idle">
              <h1>{number}</h1>
              <p>{isReceiver ? "waiting" : "ready"}</p>
            </div>
          )}

          {call?.state === "ringing" && (
            <div className="screen incoming">
              <div className="avatar">{number?.[0] || "?"}</div>
              <h2>{number}</h2>
              <p className="label">incoming call</p>
              <p className="from">from {call?.from}</p>
            </div>
          )}

          <div className="dialpad">
            {!isReceiver && (
              <input
                className="number-input"
                value={number}
                onChange={(e) => setNumber(e.target.value)}
                placeholder="Number"
              />
            )}

            <div className="action-row">
              {!isReceiver && onCreateCall && (
                <button className="btn dial" onClick={onCreateCall} disabled={isBusy}>
                  Call
                </button>
              )}
              <button className="btn answer" onClick={onAnswer} disabled={!canAnswer}>
                Answer
              </button>
              <button className="btn hangup" onClick={onHangup} disabled={!call}>
                End
              </button>
            </div>

            <div className="keypad">
              {KEYPAD.map((d) => (
                <button
                  key={d}
                  className="key"
                  onClick={() => onSendDigit(d)}
                  disabled={!canSendDigits}
                >
                  {d}
                </button>
              ))}
            </div>

            <p className="message">{message}</p>
          </div>
        </div>
      </div>

      <style jsx>{`
        .phone-panel {
          flex: 1;
          display: flex;
          flex-direction: column;
          align-items: center;
          justify-content: center;
          padding: 20px;
        }

        .phone-header {
          width: 100%;
          max-width: 340px;
          display: flex;
          justify-content: space-between;
          align-items: center;
          margin-bottom: 12px;
          padding: 0 8px;
        }

        .phone-title {
          font-size: 13px;
          font-weight: 500;
          letter-spacing: 2px;
          color: #888;
        }

        .status { font-size: 11px; }
        .status.online { color: #fff; }
        .status.backend { color: #888; }
        .status.offline { color: #555; }

        .phone-container {
          position: relative;
          width: 340px;
          height: 640px;
        }

        .canvas-bg {
          position: absolute;
          top: 0;
          left: 0;
          width: 100%;
          height: 100%;
          z-index: 1;
        }

        .phone-overlay {
          position: relative;
          z-index: 2;
          height: 100%;
          display: flex;
          flex-direction: column;
          padding: 18px;
          background: rgba(0,0,0,0.5);
          backdrop-filter: blur(8px);
          border-radius: 28px;
          border: 1px solid #333;
        }

        .status-bar {
          display: flex;
          justify-content: space-between;
          padding: 6px 0 14px;
          border-bottom: 1px solid #333;
          font-size: 13px;
        }

        .screen {
          flex: 1;
          display: flex;
          flex-direction: column;
          align-items: center;
          justify-content: center;
        }

        .idle h1 { font-size: 24px; font-weight: 300; }
        .idle p { color: #666; margin-top: 6px; font-size: 13px; }

        .active-call .avatar, .incoming .avatar {
          width: 70px;
          height: 70px;
          border-radius: 50%;
          background: #fff;
          color: #000;
          display: flex;
          align-items: center;
          justify-content: center;
          font-size: 30px;
          font-weight: 500;
          margin-bottom: 16px;
        }

        .active-call h2, .incoming h2 { font-size: 22px; font-weight: 400; }
        .active-call .state { color: #888; text-transform: capitalize; margin: 6px 0; font-size: 13px; }
        .active-call .duration { font-size: 24px; font-family: monospace; margin: 10px 0; }
        .last-digit { color: #fff; font-size: 12px; }

        .incoming .label { color: #fff; font-size: 15px; margin: 10px 0 4px; }
        .incoming .from { color: #888; font-size: 12px; }

        .dialpad { padding: 16px 0; }
        .number-input {
          width: 100%;
          padding: 12px;
          background: #111;
          border: 1px solid #333;
          color: #fff;
          font-size: 14px;
          border-radius: 10px;
          margin-bottom: 14px;
          outline: none;
        }
        .number-input:focus { border-color: #fff; }

        .action-row { display: flex; gap: 6px; margin-bottom: 16px; }
        .btn {
          flex: 1;
          padding: 10px;
          border: 1px solid #333;
          background: #111;
          color: #fff;
          font-size: 12px;
          font-weight: 500;
          border-radius: 10px;
          cursor: pointer;
          transition: all 0.2s;
        }
        .btn:disabled { opacity: 0.3; cursor: not-allowed; }
        .btn.dial:hover { background: #fff; color: #000; border-color: #fff; }
        .btn.answer:hover { background: #fff; color: #000; border-color: #fff; }
        .btn.hangup:hover { background: #fff; color: #000; border-color: #fff; }

        .keypad {
          display: grid;
          grid-template-columns: repeat(3, 1fr);
          gap: 8px;
          margin-bottom: 12px;
        }
        .key {
          padding: 14px;
          background: #111;
          border: 1px solid #333;
          color: #fff;
          font-size: 18px;
          border-radius: 35px;
          cursor: pointer;
          transition: all 0.15s;
        }
        .key:hover { background: #fff; color: #000; border-color: #fff; }
        .key:disabled { opacity: 0.2; }

        .message {
          text-align: center;
          color: #888;
          font-size: 11px;
        }
      `}</style>
    </div>
  );
}

// ============================================================================
// PHONE MODEL
// ============================================================================

function PhoneModel() {
  return (
    <group rotation={[-0.2, 0.5, 0.05]} position={[0, -0.1, 0]}>
      <RoundedBox args={[2.0, 4.0, 0.22]} radius={0.24} smoothness={6}>
        <meshPhysicalMaterial color="#111" roughness={0.3} metalness={0.85} clearcoat={1} clearcoatRoughness={0.15} />
      </RoundedBox>
      <RoundedBox args={[1.7, 3.6, 0.04]} radius={0.14} smoothness={6} position={[0, 0, 0.1]}>
        <meshStandardMaterial color="#050505" />
      </RoundedBox>
      <mesh position={[0, 1.6, 0.12]}>
        <capsuleGeometry args={[0.12, 0.26, 8, 16]} />
        <meshStandardMaterial color="#0a0a0a" metalness={0.7} roughness={0.25} />
      </mesh>
      <mesh position={[-0.55, 1.8, 0.12]}>
        <sphereGeometry args={[0.035, 24, 24]} />
        <meshStandardMaterial color="#000" />
      </mesh>
    </group>
  );
}

// ============================================================================
// HELPERS
// ============================================================================

function formatClock(d: Date) {
  return `${d.getHours().toString().padStart(2, '0')}:${d.getMinutes().toString().padStart(2, '0')}`;
}

function formatTime(v: string) {
  const d = new Date(v);
  return `${d.getHours().toString().padStart(2, '0')}:${d.getMinutes().toString().padStart(2, '0')}:${d.getSeconds().toString().padStart(2, '0')}`;
}