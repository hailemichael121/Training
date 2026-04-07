"use client";

import { useState } from "react";

export default function Home() {
  const [phone, setPhone] = useState("");
  const [otp, setOtp] = useState("");
  const [step, setStep] = useState<"phone" | "otp">("phone");
  const [message, setMessage] = useState("");

  const backendUrl = "http://backend:8080"; // Docker internal network

  const handleSendOTP = async () => {
    if (!phone) return setMessage("Please enter a phone number");

    try {
      const res = await fetch(`${backendUrl}/generate-otp`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ phone }),
      });

      const data = await res.json();
      if (res.ok) {
        setMessage(data.message);
        setStep("otp");
      } else {
        setMessage(data.message || "Error sending OTP");
      }
    } catch (err) {
      console.error(err);
      setMessage("Failed to connect to backend");
    }
  };

  const handleVerifyOTP = async () => {
    if (!otp) return setMessage("Please enter the OTP");

    try {
      const res = await fetch(`${backendUrl}/verify-otp`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ phone, code: otp }),
      });

      const data = await res.json();
      if (res.ok) {
        setMessage("OTP verified successfully 🎉");
        setStep("phone");
        setPhone("");
        setOtp("");
      } else {
        setMessage(data.message || "Invalid OTP");
      }
    } catch (err) {
      console.error(err);
      setMessage("Failed to connect to backend");
    }
  };

  return (
    <div style={{ maxWidth: 400, margin: "50px auto", fontFamily: "sans-serif" }}>
      <h1>Call OTP System</h1>
      <p>{message}</p>

      {step === "phone" && (
        <>
          <input
            type="text"
            placeholder="Enter phone number"
            value={phone}
            onChange={(e) => setPhone(e.target.value)}
            style={{ width: "100%", padding: 10, marginBottom: 10 }}
          />
          <button onClick={handleSendOTP} style={{ width: "100%", padding: 10 }}>
            Send OTP
          </button>
        </>
      )}

      {step === "otp" && (
        <>
          <input
            type="text"
            placeholder="Enter OTP"
            value={otp}
            onChange={(e) => setOtp(e.target.value)}
            style={{ width: "100%", padding: 10, marginBottom: 10 }}
          />
          <button onClick={handleVerifyOTP} style={{ width: "100%", padding: 10 }}>
            Verify OTP
          </button>
          <button
            onClick={() => setStep("phone")}
            style={{ width: "100%", padding: 10, marginTop: 10, background: "#eee" }}
          >
            Change Phone
          </button>
        </>
      )}
    </div>
  );
}