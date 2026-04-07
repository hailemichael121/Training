"use client";

import { useEffect, useState } from "react";

export default function Home() {
  const [msg, setMsg] = useState("");

  useEffect(() => {
    fetch("http://backend:8080")
      .then(res => res.text())
      .then(setMsg);
  }, []);

  return (
    <div style={{ padding: 20 }}>
      <h1>Frontend</h1>
      <p>{msg}</p>
    </div>
  );
}