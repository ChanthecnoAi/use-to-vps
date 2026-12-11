import { useEffect, useMemo, useState } from "react";
import {
  ResponsiveContainer,
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Brush,
} from "recharts";
import {
  Cpu,
  MemoryStick,
  HardDrive,
  CircuitBoard,
  CalendarDays,
  Download,
  Activity,
  Server,
  RefreshCw,
  Clock3,
  TrendingUp,
  AlertCircle,
} from "lucide-react";
import { apiFetch } from "../lib/api";

const API = {
  metrics: "/api/metrics",
  history: "/api/history",
};

const PERIODS = [
  { label: "Last 1 Hour", value: 1 },
  { label: "Last 6 Hours", value: 6 },
  { label: "Last 24 Hours", value: 24 },
];

const METRICS = [
  { key: "ram", label: "RAM", color: "#4f46e5" },
  { key: "cpu", label: "CPU", color: "#0891b2" },
  { key: "gpu", label: "GPU", color: "#7c3aed" },
  { key: "storage", label: "Storage", color: "#ca8a04" },
];

const EMPTY_METRICS = {
  ram: { usage: 0, used: "0 GB", total: "0 GB", status: "Waiting" },
  cpu: { usage: 0, cores: 0, status: "Waiting" },
  gpu: { usage: 0, name: "Not detected", status: "Not Available" },
  storage: { usage: 0, used: "0 GB", total: "0 GB", status: "Waiting" },
};

function safeNumber(value) {
  const number = Number(value);
  return Number.isFinite(number) ? Math.max(0, Math.min(100, number)) : 0;
}

function Gauge({ value, color }) {
  const percentage = safeNumber(value);

  return (
    <div
      className="relative flex items-center justify-center w-[116px] h-[116px] rounded-full shrink-0"
      style={{
        background: `conic-gradient(${color} ${percentage * 3.6}deg, #e5e7eb 0deg)`,
      }}
    >
      <div className="absolute inset-[7px] rounded-full bg-white border border-gray-100" />
      <span className="relative z-10 text-[25px] font-bold tracking-tight text-gray-900">
        {percentage.toFixed(0)}%
      </span>
    </div>
  );
}

function ResourceCard({
  title,
  icon: Icon,
  resource,
  color,
  description,
  subDescription,
}) {
  const usage = safeNumber(resource?.usage);
  const status = resource?.status || "Waiting";

  return (
    <div className="bg-white border border-gray-200 rounded-lg p-4 shadow-sm min-w-0 hover:shadow-md transition-shadow">
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <Icon size={16} className="text-gray-500" />
          <h3 className="text-sm font-semibold text-gray-900">{title}</h3>
        </div>
        <span
          className={`text-[10px] px-2 py-1 rounded-full ${
            status === "Active"
              ? "bg-indigo-50 text-indigo-600"
              : status === "Available"
                ? "bg-emerald-50 text-emerald-600"
                : status === "Not Available"
                  ? "bg-gray-100 text-gray-500"
                  : "bg-gray-100 text-gray-600"
          }`}
        >
          {status}
        </span>
      </div>

      <div className="flex justify-center mt-5 mb-4">
        <Gauge value={usage} color={color} />
      </div>

      <div className="text-center min-w-0">
        <p className="text-xs font-semibold text-gray-900 truncate">
          {description}
        </p>
        <p className="text-[11px] text-gray-500 mt-1 truncate">
          {subDescription}
        </p>
      </div>
    </div>
  );
}

function CustomTooltip({ active, payload }) {
  if (!active || !payload?.length) return null;

  const point = payload[0]?.payload;

  return (
    <div className="bg-white border border-gray-200 shadow-lg rounded-lg p-3 min-w-[160px]">
      <p className="text-xs font-semibold text-gray-900 mb-2">{point?.date}</p>
      <p className="text-[10px] text-gray-500 mb-2">{point?.time}</p>

      {payload.map((item) => (
        <div
          key={item.dataKey}
          className="flex items-center justify-between gap-5 mb-1"
        >
          <span className="flex items-center gap-2 text-xs text-gray-600">
            <span
              className="w-2 h-2 rounded-full"
              style={{ backgroundColor: item.color }}
            />
            {item.name}
          </span>
          <span className="text-xs font-semibold text-gray-900">
            {Number(item.value).toFixed(1)}%
          </span>
        </div>
      ))}
    </div>
  );
}

function Dashboard() {
  const [metrics, setMetrics] = useState(EMPTY_METRICS);
  const [history, setHistory] = useState([]);
  const [activeFilter, setActiveFilter] = useState("all");
  const [period, setPeriod] = useState(24);
  const [connected, setConnected] = useState(false);
  const [lastUpdate, setLastUpdate] = useState(null);
  const [error, setError] = useState("");
  const [refreshing, setRefreshing] = useState(false);

  useEffect(() => {
    let mounted = true;

    const updateMetrics = async () => {
      try {
        const response = await apiFetch(API.metrics, { cache: "no-store" });

        if (!response.ok) throw new Error("Metrics API unavailable");

        const data = await response.json();

        if (!mounted) return;

        setMetrics({
          ...EMPTY_METRICS,
          ...data,
        });

        setConnected(true);
        setLastUpdate(new Date());
        setError("");
      } catch (err) {
        if (!mounted) return;
        setConnected(false);
        setError(err.message);
      }
    };

    updateMetrics();

    const interval = setInterval(updateMetrics, 1000);

    return () => {
      mounted = false;
      clearInterval(interval);
    };
  }, []);

  useEffect(() => {
    let mounted = true;

    const updateHistory = async () => {
      try {
        const response = await apiFetch(API.history, { cache: "no-store" });

        if (!response.ok) throw new Error("History API unavailable");

        const data = await response.json();

        if (!mounted) return;

        setHistory(Array.isArray(data) ? data : []);
      } catch (err) {
        console.error(err);
      }
    };

    updateHistory();

    const interval = setInterval(updateHistory, 5000);

    return () => {
      mounted = false;
      clearInterval(interval);
    };
  }, []);

  const filteredHistory = useMemo(() => {
    const cutoff = Date.now() - period * 60 * 60 * 1000;

    return history
      .filter((item) => {
        const timestamp = new Date(item.time).getTime();
        return Number.isFinite(timestamp) && timestamp >= cutoff;
      })
      .map((item) => ({
        ...item,
        timestamp: new Date(item.time).getTime(),
        time: new Date(item.time).toLocaleTimeString("id-ID", {
          hour: "2-digit",
          minute: "2-digit",
          second: "2-digit",
        }),
        date: new Date(item.time).toLocaleDateString("id-ID"),
      }));
  }, [history, period]);

  const visibleMetrics = METRICS.filter(
    (item) => activeFilter === "all" || activeFilter === item.key,
  );

  const peaks = useMemo(() => {
    const result = {};

    METRICS.forEach((metric) => {
      result[metric.key] = filteredHistory.reduce(
        (max, item) => Math.max(max, safeNumber(item[metric.key])),
        0,
      );
    });

    return result;
  }, [filteredHistory]);

  const handleExport = () => {
    if (!filteredHistory.length) return;

    const headers = ["Timestamp", "RAM", "CPU", "GPU", "Storage"];

    const rows = filteredHistory.map((item) => [
      item.time,
      item.ram,
      item.cpu,
      item.gpu,
      item.storage,
    ]);

    const csv = [headers.join(","), ...rows.map((row) => row.join(","))].join(
      "\n",
    );

    const blob = new Blob([csv], { type: "text/csv;charset=utf-8;" });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");

    link.href = url;
    link.download = `use-to-vps-report-${Date.now()}.csv`;
    link.click();

    URL.revokeObjectURL(url);
  };

  const refreshData = async () => {
    setRefreshing(true);

    try {
      const [metricsResponse, historyResponse] = await Promise.all([
        apiFetch(API.metrics, { cache: "no-store" }),
        apiFetch(API.history, { cache: "no-store" }),
      ]);

      if (!metricsResponse.ok || !historyResponse.ok) {
        throw new Error("Unable to refresh monitoring data");
      }

      const metricsData = await metricsResponse.json();
      const historyData = await historyResponse.json();

      setMetrics({ ...EMPTY_METRICS, ...metricsData });
      setHistory(Array.isArray(historyData) ? historyData : []);
      setConnected(true);
      setLastUpdate(new Date());
      setError("");
    } catch (err) {
      setConnected(false);
      setError(err.message);
    } finally {
      setRefreshing(false);
    }
  };

  return (
    <div className="w-full min-h-screen bg-[#f8fafc] p-5 lg:p-7">
      <div className="flex items-center justify-between gap-4 mb-7">
        <div>
          <h1 className="text-[23px] font-bold text-gray-900">Dashboard</h1>
          <p className="text-xs text-gray-500 mt-1">Overview / Dashboard</p>
        </div>

        <button
          onClick={refreshData}
          disabled={refreshing}
          className="flex items-center gap-2 px-3 py-2 bg-white border border-gray-200 rounded-md text-xs text-gray-700 hover:bg-gray-50 disabled:opacity-50"
        >
          <RefreshCw size={14} className={refreshing ? "animate-spin" : ""} />
          Refresh
        </button>
      </div>

      <div className="flex items-center justify-between bg-white border border-gray-200 rounded-lg px-4 py-3 mb-5">
        <div className="flex items-center gap-3">
          <div
            className={`w-2.5 h-2.5 rounded-full ${
              connected ? "bg-emerald-500 animate-pulse" : "bg-red-500"
            }`}
          />

          <div>
            <p className="text-xs font-semibold text-gray-800">
              {connected ? "System Monitoring Active" : "System Disconnected"}
            </p>
            <p className="text-[10px] text-gray-500 mt-0.5">
              {connected
                ? "Connected to Go monitoring API"
                : error || "Waiting for server connection"}
            </p>
          </div>
        </div>

        <div className="flex items-center gap-2 text-[10px] text-gray-500">
          <Clock3 size={13} />
          {lastUpdate ? lastUpdate.toLocaleTimeString("id-ID") : "Waiting"}
        </div>
      </div>

      {error && (
        <div className="flex items-center gap-2 bg-red-50 border border-red-100 text-red-600 rounded-lg px-4 py-3 mb-5">
          <AlertCircle size={15} />
          <span className="text-xs">{error}</span>
        </div>
      )}

      <div className="grid grid-cols-4 gap-4 mb-5">
        <ResourceCard
          title="RAM"
          icon={MemoryStick}
          resource={metrics.ram}
          color="#4f46e5"
          description={`${metrics.ram.used} of ${metrics.ram.total} Used`}
          subDescription="Memory Usage"
        />

        <ResourceCard
          title="CPU"
          icon={Cpu}
          resource={metrics.cpu}
          color="#0891b2"
          description={`${safeNumber(metrics.cpu.usage).toFixed(1)}% Usage`}
          subDescription={`${metrics.cpu.cores || 0} Processor Cores`}
        />

        <ResourceCard
          title="GPU"
          icon={CircuitBoard}
          resource={metrics.gpu}
          color="#7c3aed"
          description={metrics.gpu.name || "Not detected"}
          subDescription="GPU Utilization"
        />

        <ResourceCard
          title="Storage"
          icon={HardDrive}
          resource={metrics.storage}
          color="#ca8a04"
          description={`${metrics.storage.used} of ${metrics.storage.total} Used`}
          subDescription="Disk Utilization"
        />
      </div>

      <section className="bg-white border border-gray-200 rounded-lg shadow-sm p-5">
        <div className="flex items-center justify-between gap-4 flex-wrap mb-6">
          <div>
            <div className="flex items-center gap-2">
              <Activity size={17} className="text-indigo-600" />
              <h2 className="text-sm font-bold text-gray-900">
                Performance Overview
              </h2>
            </div>

            <p className="text-[11px] text-gray-500 mt-1">
              Historical system metrics and resource consumption
            </p>
          </div>

          <div className="flex items-center gap-2 flex-wrap">
            <div className="flex items-center gap-1 bg-gray-50 border border-gray-200 rounded-md p-1">
              <button
                onClick={() => setActiveFilter("all")}
                className={`px-3 py-1.5 rounded text-[10px] ${
                  activeFilter === "all"
                    ? "bg-white text-gray-900 shadow-sm font-semibold"
                    : "text-gray-500"
                }`}
              >
                All
              </button>

              {METRICS.map((metric) => (
                <button
                  key={metric.key}
                  onClick={() => setActiveFilter(metric.key)}
                  className={`px-3 py-1.5 rounded text-[10px] ${
                    activeFilter === metric.key
                      ? "bg-white text-gray-900 shadow-sm font-semibold"
                      : "text-gray-500"
                  }`}
                >
                  {metric.label}
                </button>
              ))}
            </div>

            <div className="flex items-center gap-2 border border-gray-200 rounded-md px-2.5 py-2">
              <CalendarDays size={13} className="text-gray-500" />

              <select
                value={period}
                onChange={(event) => setPeriod(Number(event.target.value))}
                className="text-[10px] outline-none bg-transparent text-gray-700"
              >
                {PERIODS.map((item) => (
                  <option key={item.value} value={item.value}>
                    {item.label}
                  </option>
                ))}
              </select>
            </div>

            <button
              onClick={handleExport}
              disabled={!filteredHistory.length}
              className="flex items-center gap-2 border border-gray-200 rounded-md px-3 py-2 text-[10px] text-gray-700 hover:bg-gray-50 disabled:opacity-40"
            >
              <Download size={13} />
              Export
            </button>
          </div>
        </div>

        <div className="grid grid-cols-4 gap-3 mb-6">
          {METRICS.map((metric) => (
            <div
              key={metric.key}
              className="border border-gray-100 rounded-md p-3"
            >
              <div className="flex items-center gap-2 mb-2">
                <span
                  className="w-2 h-2 rounded-full"
                  style={{ backgroundColor: metric.color }}
                />
                <span className="text-[10px] text-gray-500">
                  {metric.label} Peak
                </span>
              </div>

              <p className="text-lg font-bold text-gray-900">
                {peaks[metric.key].toFixed(1)}%
              </p>
            </div>
          ))}
        </div>

        <div className="w-full h-[340px]">
          {filteredHistory.length === 0 ? (
            <div className="h-full flex flex-col items-center justify-center">
              <Activity size={30} className="text-gray-300 mb-3" />
              <p className="text-xs font-semibold text-gray-500">
                Waiting for monitoring data
              </p>
              <p className="text-[10px] text-gray-400 mt-1">
                Historical performance will appear here.
              </p>
            </div>
          ) : (
            <ResponsiveContainer width="100%" height="100%">
              <LineChart
                data={filteredHistory}
                margin={{ top: 10, right: 15, left: 0, bottom: 5 }}
              >
                <CartesianGrid
                  stroke="#e5e7eb"
                  strokeDasharray="4 4"
                  vertical={false}
                />

                <XAxis
                  dataKey="time"
                  tick={{ fontSize: 10, fill: "#6b7280" }}
                  axisLine={false}
                  tickLine={false}
                  minTickGap={35}
                />

                <YAxis
                  domain={[0, 100]}
                  ticks={[0, 25, 50, 75, 100]}
                  tickFormatter={(value) => `${value}%`}
                  tick={{ fontSize: 10, fill: "#6b7280" }}
                  axisLine={false}
                  tickLine={false}
                />

                <Tooltip content={<CustomTooltip />} />

                {visibleMetrics.map((metric) => (
                  <Line
                    key={metric.key}
                    type="monotone"
                    dataKey={metric.key}
                    name={metric.label}
                    stroke={metric.color}
                    strokeWidth={2}
                    dot={false}
                    activeDot={{ r: 4 }}
                    connectNulls={false}
                    isAnimationActive={false}
                  />
                ))}

                <Brush
                  dataKey="time"
                  height={24}
                  stroke="#6366f1"
                  travellerWidth={8}
                />
              </LineChart>
            </ResponsiveContainer>
          )}
        </div>

        <div className="flex items-center justify-between flex-wrap gap-3 mt-5 pt-4 border-t border-gray-100">
          <div className="flex items-center gap-4 flex-wrap">
            {visibleMetrics.map((metric) => (
              <div key={metric.key} className="flex items-center gap-2">
                <span
                  className="w-2.5 h-2.5 rounded-full"
                  style={{ backgroundColor: metric.color }}
                />
                <span className="text-[10px] text-gray-500">
                  {metric.label}
                </span>
              </div>
            ))}
          </div>

          <div className="text-[10px] text-gray-400">
            {filteredHistory.length.toLocaleString("id-ID")} samples collected
          </div>
        </div>
      </section>

      <div className="grid grid-cols-3 gap-4 mt-5">
        <div className="bg-white border border-gray-200 rounded-lg p-4">
          <div className="flex items-center gap-2 text-gray-500 mb-2">
            <Server size={15} />
            <span className="text-[10px]">Monitoring Status</span>
          </div>
          <p className="text-sm font-semibold text-gray-900">
            {connected ? "Operational" : "Disconnected"}
          </p>
        </div>

        <div className="bg-white border border-gray-200 rounded-lg p-4">
          <div className="flex items-center gap-2 text-gray-500 mb-2">
            <TrendingUp size={15} />
            <span className="text-[10px]">Collected Samples</span>
          </div>
          <p className="text-sm font-semibold text-gray-900">
            {history.length.toLocaleString("id-ID")}
          </p>
        </div>

        <div className="bg-white border border-gray-200 rounded-lg p-4">
          <div className="flex items-center gap-2 text-gray-500 mb-2">
            <Clock3 size={15} />
            <span className="text-[10px]">Last Update</span>
          </div>
          <p className="text-sm font-semibold text-gray-900">
            {lastUpdate ? lastUpdate.toLocaleTimeString("id-ID") : "Waiting"}
          </p>
        </div>
      </div>
    </div>
  );
}

export default Dashboard;
