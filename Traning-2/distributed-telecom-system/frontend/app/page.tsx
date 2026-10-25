'use client';

import { useState, useEffect, useCallback, useRef } from 'react';

const API_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

interface CallEvent {
  id: string;
  call_id: string;
  type: string;
  message: string;
  digit?: string;
  occurred_at: string;
  payload?: Record<string, any>;
}

interface Call {
  id: string;
  channel_id: string;
  from: string;
  to: string;
  state: string;
  created_at: string;
  updated_at: string;
  mode?: string;
  last_digit?: string;
  events?: CallEvent[];
}

export default function Home() {
  const [calls, setCalls] = useState<Call[]>([]);
  const [selectedCall, setSelectedCall] = useState<Call | null>(null);
  const [from, setFrom] = useState('web-user');
  const [to, setTo] = useState('300');
  const [loading, setLoading] = useState(false);
  const [message, setMessage] = useState('');
  const [systemStatus, setSystemStatus] = useState<'online' | 'offline'>('offline');
  const [events, setEvents] = useState<CallEvent[]>([]);
  const eventSourceRef = useRef<EventSource | null>(null);

  // Load all calls
  const loadCalls = useCallback(async () => {
    try {
      const response = await fetch(`${API_URL}/calls`);
      if (!response.ok) throw new Error('Failed to load calls');
      const data = await response.json();
      const callsList = data.calls || [];
      setCalls(callsList);
      setSystemStatus('online');
      
      // Auto-select first call if none selected
      if (callsList.length > 0 && !selectedCall) {
        loadCallDetails(callsList[0].id);
      }
    } catch (error) {
      console.error('Error loading calls:', error);
      setSystemStatus('offline');
      setMessage('Cannot connect to backend server');
    }
  }, [selectedCall]);

  // Load single call details
  const loadCallDetails = async (callId: string) => {
    try {
      const response = await fetch(`${API_URL}/calls/${callId}`);
      if (!response.ok) throw new Error('Failed to load call details');
      const call = await response.json();
      setSelectedCall(call);
      if (call.events) {
        setEvents(call.events);
      }
    } catch (error) {
      console.error('Error loading call details:', error);
    }
  };

  // Create new call
  const createCall = async () => {
    if (!from.trim() || !to.trim()) {
      setMessage('Please enter both caller and receiver numbers');
      return;
    }

    setLoading(true);
    setMessage(`Calling ${to}...`);
    
    try {
      const response = await fetch(`${API_URL}/calls`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ from: from.trim(), to: to.trim() }),
      });
      
      if (!response.ok) throw new Error('Failed to create call');
      
      const data = await response.json();
      setMessage(`Call created: ${data.call?.id || 'success'}`);
      await loadCalls();
      
      if (data.call?.id) {
        loadCallDetails(data.call.id);
      }
    } catch (error) {
      console.error('Error creating call:', error);
      setMessage('Failed to create call. Is the backend running?');
    } finally {
      setLoading(false);
      setTimeout(() => setMessage(''), 3000);
    }
  };

  // Answer call
  const answerCall = async (callId: string) => {
    setLoading(true);
    setMessage('Answering call...');
    
    try {
      const response = await fetch(`${API_URL}/calls/${callId}/answer`, {
        method: 'POST',
      });
      
      if (!response.ok) throw new Error('Failed to answer call');
      
      setMessage('Call answered!');
      await loadCallDetails(callId);
      await loadCalls();
    } catch (error) {
      console.error('Error answering call:', error);
      setMessage('Failed to answer call');
    } finally {
      setLoading(false);
      setTimeout(() => setMessage(''), 2000);
    }
  };

  // Send DTMF
  const sendDTMF = async (callId: string, digit: string) => {
    try {
      const response = await fetch(`${API_URL}/calls/${callId}/dtmf`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ digit }),
      });
      
      if (!response.ok) throw new Error('Failed to send DTMF');
      
      setMessage(`Sent: ${digit}`);
      await loadCallDetails(callId);
      setTimeout(() => setMessage(''), 1000);
    } catch (error) {
      console.error('Error sending DTMF:', error);
      setMessage('Failed to send DTMF');
    }
  };

  // Hangup call
  const hangupCall = async (callId: string) => {
    setLoading(true);
    setMessage('Hanging up...');
    
    try {
      const response = await fetch(`${API_URL}/calls/${callId}/hangup`, {
        method: 'POST',
      });
      
      if (!response.ok) throw new Error('Failed to hangup call');
      
      setMessage('Call ended');
      await loadCalls();
      setSelectedCall(null);
      setEvents([]);
    } catch (error) {
      console.error('Error hanging up call:', error);
      setMessage('Failed to hangup call');
    } finally {
      setLoading(false);
      setTimeout(() => setMessage(''), 2000);
    }
  };

  // Setup SSE for real-time events
  useEffect(() => {
    if (eventSourceRef.current) {
      eventSourceRef.current.close();
    }

    const eventSource = new EventSource(`${API_URL}/events/stream`);
    eventSourceRef.current = eventSource;

    eventSource.onmessage = (event) => {
      try {
        const eventData: CallEvent = JSON.parse(event.data);
        setEvents(prev => [eventData, ...prev].slice(0, 50));
        
        // Refresh call if it's the selected one
        if (selectedCall && eventData.call_id === selectedCall.id) {
          loadCallDetails(selectedCall.id);
        }
        
        // Always refresh calls list
        loadCalls();
      } catch (error) {
        console.error('Error parsing SSE event:', error);
      }
    };

    eventSource.onerror = (error) => {
      console.error('SSE connection error:', error);
      eventSource.close();
      setTimeout(() => {
        if (eventSourceRef.current?.readyState === EventSource.CLOSED) {
          eventSourceRef.current = new EventSource(`${API_URL}/events/stream`);
        }
      }, 5000);
    };

    return () => {
      if (eventSourceRef.current) {
        eventSourceRef.current.close();
      }
    };
  }, [selectedCall?.id, loadCalls]);

  // Initial load and polling
  useEffect(() => {
    loadCalls();
    const interval = setInterval(loadCalls, 3000);
    return () => clearInterval(interval);
  }, [loadCalls]);

  const formatTime = (timestamp: string) => {
    const date = new Date(timestamp);
    return date.toLocaleTimeString();
  };

  const getCallStateColor = (state: string) => {
    switch (state) {
      case 'ringing': return '#ff9800';
      case 'answered': return '#4caf50';
      case 'prompting': return '#2196f3';
      case 'waiting_input': return '#9c27b0';
      case 'ended': return '#f44336';
      default: return '#757575';
    }
  };

  const isCallActive = (state: string) => {
    return ['ringing', 'answered', 'prompting', 'waiting_input', 'processing'].includes(state);
  };

  return (
    <div className="container">
      {/* Header */}
      <div className="header">
        <div className="header-content">
          <div className="logo">
            <span className="logo-icon">📞</span>
            <h1>Distributed Telecom System</h1>
          </div>
          <div className="status">
            <div className={`status-dot ${systemStatus === 'online' ? 'online' : 'offline'}`} />
            <span>{systemStatus === 'online' ? 'Connected' : 'Offline'}</span>
          </div>
        </div>
      </div>

      {/* Main Content */}
      <div className="main-content">
        {/* Left Panel - Call Controls */}
        <div className="panel controls-panel">
          <h2>Make a Call</h2>
          <div className="input-group">
            <label>From (Caller ID)</label>
            <input
              type="text"
              value={from}
              onChange={(e) => setFrom(e.target.value)}
              placeholder="e.g., web-user, 100"
              disabled={loading}
            />
          </div>
          <div className="input-group">
            <label>To (Extension)</label>
            <input
              type="text"
              value={to}
              onChange={(e) => setTo(e.target.value)}
              placeholder="e.g., 100, 200, 300"
              disabled={loading}
            />
          </div>
          <button 
            className="btn btn-primary btn-call" 
            onClick={createCall}
            disabled={loading}
          >
            {loading ? 'Calling...' : '📞 Call'}
          </button>

          {message && (
            <div className="message">{message}</div>
          )}

          {/* Selected Call Details */}
          {selectedCall && (
            <div className="call-details">
              <h3>Current Call</h3>
              <div className="call-info">
                <div className="info-row">
                  <span className="label">From:</span>
                  <span className="value">{selectedCall.from}</span>
                </div>
                <div className="info-row">
                  <span className="label">To:</span>
                  <span className="value">{selectedCall.to}</span>
                </div>
                <div className="info-row">
                  <span className="label">State:</span>
                  <span className="value" style={{ color: getCallStateColor(selectedCall.state) }}>
                    {selectedCall.state.replace('_', ' ')}
                  </span>
                </div>
                {selectedCall.last_digit && (
                  <div className="info-row">
                    <span className="label">Last DTMF:</span>
                    <span className="value digit">{selectedCall.last_digit}</span>
                  </div>
                )}
                <div className="info-row">
                  <span className="label">Duration:</span>
                  <span className="value">
                    {new Date(selectedCall.created_at).toLocaleTimeString()}
                  </span>
                </div>
              </div>

              {/* Call Actions */}
              <div className="call-actions">
                {selectedCall.state === 'ringing' && (
                  <button 
                    className="btn btn-success"
                    onClick={() => answerCall(selectedCall.id)}
                    disabled={loading}
                  >
                    📞 Answer
                  </button>
                )}
                {isCallActive(selectedCall.state) && (
                  <button 
                    className="btn btn-danger"
                    onClick={() => hangupCall(selectedCall.id)}
                    disabled={loading}
                  >
                    🔴 Hangup
                  </button>
                )}
              </div>

              {/* DTMF Keypad */}
              {isCallActive(selectedCall.state) && (
                <div className="keypad">
                  <h4>DTMF Keypad</h4>
                  <div className="keypad-grid">
                    {['1', '2', '3', '4', '5', '6', '7', '8', '9', '*', '0', '#'].map(digit => (
                      <button
                        key={digit}
                        className="keypad-btn"
                        onClick={() => sendDTMF(selectedCall.id, digit)}
                        disabled={loading}
                      >
                        {digit}
                      </button>
                    ))}
                  </div>
                </div>
              )}
            </div>
          )}
        </div>

        {/* Right Panel - Calls List */}
        <div className="panel calls-panel">
          <h2>Active Calls ({calls.length})</h2>
          <div className="calls-list">
            {calls.length === 0 ? (
              <div className="empty-state">
                <span className="empty-icon">📭</span>
                <p>No active calls</p>
                <small>Make a call using the form on the left</small>
              </div>
            ) : (
              calls.map(call => (
                <div
                  key={call.id}
                  className={`call-card ${selectedCall?.id === call.id ? 'selected' : ''}`}
                  onClick={() => loadCallDetails(call.id)}
                >
                  <div className="call-card-header">
                    <span className="call-direction">
                      {call.from} → {call.to}
                    </span>
                    <span className="call-state" style={{ color: getCallStateColor(call.state) }}>
                      {call.state}
                    </span>
                  </div>
                  <div className="call-card-body">
                    <span className="call-time">{formatTime(call.created_at)}</span>
                    {call.last_digit && (
                      <span className="call-last-digit">Last: {call.last_digit}</span>
                    )}
                  </div>
                </div>
              ))
            )}
          </div>
        </div>
      </div>

      {/* Events Panel */}
      <div className="events-panel">
        <h2>Real-time Events</h2>
        <div className="events-list">
          {events.length === 0 ? (
            <div className="empty-state small">
              <p>No events yet</p>
              <small>Events will appear here as they happen</small>
            </div>
          ) : (
            events.map(event => (
              <div key={event.id} className="event-item">
                <div className="event-time">{formatTime(event.occurred_at)}</div>
                <div className="event-content">
                  <span className={`event-type event-${event.type}`}>{event.type}</span>
                  <span className="event-message">{event.message}</span>
                  {event.digit && (
                    <span className="event-digit">DTMF: {event.digit}</span>
                  )}
                </div>
              </div>
            ))
          )}
        </div>
      </div>

      <style jsx>{`
        .container {
          min-height: 100vh;
          background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
          padding: 20px;
        }

        .header {
          background: white;
          border-radius: 12px;
          padding: 20px 30px;
          margin-bottom: 20px;
          box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }

        .header-content {
          display: flex;
          justify-content: space-between;
          align-items: center;
        }

        .logo {
          display: flex;
          align-items: center;
          gap: 10px;
        }

        .logo-icon {
          font-size: 28px;
        }

        .logo h1 {
          font-size: 24px;
          color: #333;
          margin: 0;
        }

        .status {
          display: flex;
          align-items: center;
          gap: 8px;
          padding: 6px 12px;
          background: #f5f5f5;
          border-radius: 20px;
        }

        .status-dot {
          width: 10px;
          height: 10px;
          border-radius: 50%;
        }

        .status-dot.online {
          background: #4caf50;
          animation: pulse 2s infinite;
        }

        .status-dot.offline {
          background: #f44336;
        }

        .main-content {
          display: grid;
          grid-template-columns: 1fr 1fr;
          gap: 20px;
          margin-bottom: 20px;
        }

        .panel {
          background: white;
          border-radius: 12px;
          padding: 24px;
          box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }

        .controls-panel h2,
        .calls-panel h2,
        .events-panel h2 {
          font-size: 20px;
          margin-bottom: 20px;
          color: #333;
        }

        .input-group {
          margin-bottom: 16px;
        }

        .input-group label {
          display: block;
          margin-bottom: 6px;
          color: #666;
          font-size: 14px;
          font-weight: 500;
        }

        .input-group input {
          width: 100%;
          padding: 10px 12px;
          border: 1px solid #ddd;
          border-radius: 8px;
          font-size: 14px;
          transition: border-color 0.3s;
        }

        .input-group input:focus {
          outline: none;
          border-color: #667eea;
        }

        .btn {
          padding: 12px 24px;
          border: none;
          border-radius: 8px;
          font-size: 14px;
          font-weight: 600;
          cursor: pointer;
          transition: all 0.3s;
        }

        .btn-primary {
          background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
          color: white;
        }

        .btn-primary:hover:not(:disabled) {
          transform: translateY(-2px);
          box-shadow: 0 5px 15px rgba(0,0,0,0.2);
        }

        .btn-success {
          background: #4caf50;
          color: white;
        }

        .btn-danger {
          background: #f44336;
          color: white;
        }

        .btn-call {
          width: 100%;
          font-size: 16px;
          margin-top: 8px;
        }

        .btn:disabled {
          opacity: 0.6;
          cursor: not-allowed;
        }

        .message {
          margin-top: 16px;
          padding: 10px;
          background: #f5f5f5;
          border-radius: 8px;
          text-align: center;
          font-size: 14px;
          color: #666;
        }

        .call-details {
          margin-top: 24px;
          padding-top: 24px;
          border-top: 1px solid #eee;
        }

        .call-details h3 {
          font-size: 18px;
          margin-bottom: 16px;
          color: #333;
        }

        .call-info {
          background: #f9f9f9;
          border-radius: 8px;
          padding: 12px;
          margin-bottom: 16px;
        }

        .info-row {
          display: flex;
          justify-content: space-between;
          padding: 8px 0;
          border-bottom: 1px solid #eee;
        }

        .info-row:last-child {
          border-bottom: none;
        }

        .info-row .label {
          font-weight: 500;
          color: #666;
        }

        .info-row .value {
          color: #333;
        }

        .info-row .value.digit {
          font-weight: bold;
          font-size: 18px;
        }

        .call-actions {
          display: flex;
          gap: 10px;
          margin-bottom: 20px;
        }

        .call-actions .btn {
          flex: 1;
        }

        .keypad {
          margin-top: 20px;
        }

        .keypad h4 {
          margin-bottom: 12px;
          color: #666;
        }

        .keypad-grid {
          display: grid;
          grid-template-columns: repeat(3, 1fr);
          gap: 10px;
        }

        .keypad-btn {
          padding: 15px;
          background: #f5f5f5;
          border: 1px solid #ddd;
          border-radius: 8px;
          font-size: 20px;
          font-weight: bold;
          cursor: pointer;
          transition: all 0.2s;
        }

        .keypad-btn:hover:not(:disabled) {
          background: #667eea;
          color: white;
          transform: scale(1.05);
        }

        .keypad-btn:disabled {
          opacity: 0.5;
          cursor: not-allowed;
        }

        .calls-list {
          max-height: 500px;
          overflow-y: auto;
        }

        .call-card {
          padding: 16px;
          border: 1px solid #eee;
          border-radius: 8px;
          margin-bottom: 12px;
          cursor: pointer;
          transition: all 0.2s;
        }

        .call-card:hover {
          border-color: #667eea;
          transform: translateX(4px);
        }

        .call-card.selected {
          background: #f0f0ff;
          border-color: #667eea;
        }

        .call-card-header {
          display: flex;
          justify-content: space-between;
          margin-bottom: 8px;
        }

        .call-direction {
          font-weight: 600;
          color: #333;
        }

        .call-state {
          font-size: 12px;
          text-transform: uppercase;
          font-weight: 500;
        }

        .call-card-body {
          display: flex;
          justify-content: space-between;
          font-size: 12px;
          color: #999;
        }

        .events-panel {
          background: white;
          border-radius: 12px;
          padding: 24px;
          box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }

        .events-list {
          max-height: 300px;
          overflow-y: auto;
        }

        .event-item {
          display: flex;
          gap: 16px;
          padding: 12px;
          border-bottom: 1px solid #f0f0f0;
          font-size: 13px;
        }

        .event-time {
          color: #999;
          font-family: monospace;
          min-width: 80px;
        }

        .event-content {
          flex: 1;
          display: flex;
          gap: 12px;
          align-items: center;
          flex-wrap: wrap;
        }

        .event-type {
          padding: 2px 8px;
          border-radius: 4px;
          font-size: 11px;
          font-weight: 600;
          text-transform: uppercase;
        }

        .event-incoming_call { background: #e3f2fd; color: #1976d2; }
        .event-answer { background: #e8f5e8; color: #388e3c; }
        .event-dtmf_received { background: #fff3e0; color: #f57c00; }
        .event-hangup { background: #ffebee; color: #d32f2f; }
        .event-await_dtmf { background: #f3e5f5; color: #7b1fa2; }

        .event-message {
          color: #666;
        }

        .event-digit {
          padding: 2px 8px;
          background: #f5f5f5;
          border-radius: 4px;
          font-family: monospace;
          font-weight: bold;
        }

        .empty-state {
          text-align: center;
          padding: 40px 20px;
          color: #999;
        }

        .empty-state.small {
          padding: 20px;
        }

        .empty-icon {
          font-size: 48px;
          display: block;
          margin-bottom: 12px;
        }

        @keyframes pulse {
          0%, 100% {
            opacity: 1;
          }
          50% {
            opacity: 0.5;
          }
        }

        @media (max-width: 768px) {
          .main-content {
            grid-template-columns: 1fr;
          }
          
          .logo h1 {
            font-size: 18px;
          }
        }
      `}</style>
    </div>
  );
}