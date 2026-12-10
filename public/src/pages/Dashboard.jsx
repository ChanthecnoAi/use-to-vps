import { useState } from "react";
import {
  Cpu,
  MemoryStick,
  HardDrive,
  CircuitBoard,
  CalendarDays,
  Download,
  Activity,
} from "lucide-react";

import {
  ResponsiveContainer,
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
} from "recharts";

// Data awal. Nantinya dihubungkan dengan API Go.
const initialMetrics = {
  ram: {
    usage: 0,
    used: "0 GB",
    total: "0 GB",
    status: "Waiting",
  },
  cpu: {
    usage: 0,
    cores: 0,
    status: "Waiting",
  },
  gpu: {
    usage: 0,
    name: "Not detected",
    status: "Not Available",
  },
  storage: {
    usage: 0,
    used: "0 GB",
    total: "0 GB",
    status: "Waiting",
  },
};

const metricFilters = [
  { label: "All Metrics", value: "all" },
  { label: "RAM", value: "ram" },
  { label: "CPU", value: "cpu" },
  { label: "GPU", value: "gpu" },
  { label: "Storage", value: "storage" },
  { label: "Network", value: "network" },
];

function Gauge({ value = 0, color = "#6366f1" }) {
  const percentage = Math.min(100, Math.max(0, value));

  return (
    <div
      className="relative w-[116px] h-[116px] rounded-full flex items-center justify-center"
      style={{
        background: `conic-gradient(${color} ${percentage * 3.6}deg, #e5e7eb 0deg)`,
      }}
    >
      <div className="absolute inset-[7px] rounded-full bg-white border border-gray-200" />

      <span className="relative z-10 text-[25px] font-bold text-gray-900">
        {percentage.toFixed(0)}%
      </span>
    </div>
  );
}

function MetricCard({
  title,
  icon: Icon,
  value,
  color,
  status,
  description,
  subDescription,
}) {
  return (
    <div className="bg-white border border-gray-200 rounded-lg p-4 shadow-sm min-w-0">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-2">
          <Icon size={16} className="text-gray-500" />

          <h3 className="text-sm font-semibold text-gray-900">{title}</h3>
        </div>

        <span className="text-[10px] px-2 py-1 rounded-full bg-gray-100 text-gray-600">
          {status}
        </span>
      </div>

      <div className="flex justify-center mt-5 mb-4">
        <Gauge value={value} color={color} />
      </div>

      <div className="text-center">
        <p className="text-xs font-semibold text-gray-900">{description}</p>

        <p className="text-[11px] text-gray-500 mt-1">{subDescription}</p>
      </div>
    </div>
  );
}

function Dashboard({ metrics = initialMetrics, history = [] }) {
  const [activeFilter, setActiveFilter] = useState("all");
  const [period, setPeriod] = useState("30");

  const chartLines = [
    {
      key: "ram",
      name: "RAM",
      color: "#4f46e5",
    },
    {
      key: "cpu",
      name: "CPU",
      color: "#0891b2",
    },
    {
      key: "gpu",
      name: "GPU",
      color: "#7c3aed",
    },
    {
      key: "storage",
      name: "Storage",
      color: "#ca8a04",
    },
  ];

  const visibleLines = chartLines.filter(
    (line) => activeFilter === "all" || activeFilter === line.key,
  );

  const formatTooltip = (value) => `${Number(value).toFixed(1)}%`;

  return (
    <div className="w-full min-h-screen bg-[#f8fafc] p-5 lg:p-6">
      {/* PAGE HEADER */}
      <div className="mb-7">
        <h1 className="text-[22px] font-bold text-gray-900">Dashboard</h1>

        <p className="text-xs text-gray-500 mt-1">Overview / Dashboard</p>
      </div>

      {/* RESOURCE CARDS */}
      <div className="grid grid-cols-4 gap-4 mb-4">
        <MetricCard
          title="RAM"
          icon={MemoryStick}
          value={metrics.ram.usage}
          color="#4f46e5"
          status={metrics.ram.status}
          description={`${metrics.ram.used} of ${metrics.ram.total} Used`}
          subDescription="Memory Usage"
        />

        <MetricCard
          title="CPU"
          icon={Cpu}
          value={metrics.cpu.usage}
          color="#0891b2"
          status={metrics.cpu.status}
          description={`${metrics.cpu.usage.toFixed(1)}% Usage (${metrics.cpu.cores} Cores)`}
          subDescription="Processor Activity"
        />

        <MetricCard
          title="GPU"
          icon={CircuitBoard}
          value={metrics.gpu.usage}
          color="#7c3aed"
          status={metrics.gpu.status}
          description={`${metrics.gpu.usage.toFixed(1)}% / ${metrics.gpu.name}`}
          subDescription="GPU Utilization"
        />

        <MetricCard
          title="Storage"
          icon={HardDrive}
          value={metrics.storage.usage}
          color="#ca8a04"
          status={metrics.storage.status}
          description={`${metrics.storage.used} of ${metrics.storage.total} Used`}
          subDescription="Disk Utilization"
        />
      </div>

      {/* PERFORMANCE GRAPH */}
      <section className="bg-white border border-gray-200 rounded-lg shadow-sm p-4 lg:p-5">
        {/* GRAPH HEADER */}
        <div className="flex items-center justify-between gap-4 flex-wrap mb-6">
          <div>
            <h2 className="text-sm font-bold text-gray-900">
              Performance Overview
            </h2>

            <p className="text-[11px] text-gray-500 mt-1">
              Historical system metrics, resource consumption, and network
              throughput
            </p>
          </div>

          <div className="flex items-center gap-2 flex-wrap">
            {/* METRIC FILTER */}
            <div className="flex items-center bg-gray-50 border border-gray-200 rounded-md p-1">
              {metricFilters.map((filter) => (
                <button
                  key={filter.value}
                  onClick={() => setActiveFilter(filter.value)}
                  className={`px-2 py-1.5 text-[10px] rounded transition-colors ${
                    activeFilter === filter.value
                      ? "bg-white shadow-sm text-gray-900 font-semibold"
                      : "text-gray-500 hover:text-gray-900"
                  }`}
                >
                  {filter.label}
                </button>
              ))}
            </div>

            {/* PERIOD FILTER */}
            <div className="flex items-center gap-2 border border-gray-200 rounded-md px-2 py-2">
              <CalendarDays size={13} className="text-gray-500" />

              <select
                value={period}
                onChange={(e) => setPeriod(e.target.value)}
                className="text-[10px] outline-none bg-transparent text-gray-700 cursor-pointer"
              >
                <option value="1">Last 24 Hours</option>
                <option value="7">Last 7 Days</option>
                <option value="30">Last 30 Days</option>
                <option value="90">Last 90 Days</option>
              </select>
            </div>

            {/* EXPORT */}
            <button
              disabled={history.length === 0}
              className="flex items-center gap-2 border border-gray-200 rounded-md px-3 py-2 text-[10px] text-gray-700 hover:bg-gray-50 disabled:opacity-40"
            >
              <Download size={13} />
              Export Report
            </button>
          </div>
        </div>

        {/* GRAPH */}
        <div className="w-full h-[300px] relative">
          {history.length === 0 && (
            <div className="absolute inset-0 z-10 flex items-center justify-center pointer-events-none">
              <div className="text-center">
                <Activity size={25} className="text-gray-300 mx-auto mb-2" />

                <p className="text-xs font-medium text-gray-500">
                  Waiting for monitoring data
                </p>

                <p className="text-[10px] text-gray-400 mt-1">
                  Historical graph will appear when data is collected.
                </p>
              </div>
            </div>
          )}

          <ResponsiveContainer width="100%" height="100%">
            <LineChart
              data={history}
              margin={{
                top: 10,
                right: 10,
                left: 0,
                bottom: 5,
              }}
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
                minTickGap={30}
              />

              <YAxis
                domain={[0, 100]}
                ticks={[0, 25, 50, 75, 100]}
                tickFormatter={(value) => `${value}%`}
                tick={{ fontSize: 10, fill: "#6b7280" }}
                axisLine={false}
                tickLine={false}
              />

              <Tooltip
                formatter={formatTooltip}
                contentStyle={{
                  borderRadius: "8px",
                  border: "1px solid #e5e7eb",
                  fontSize: "11px",
                }}
              />

              {visibleLines.map((line) => (
                <Line
                  key={line.key}
                  type="monotone"
                  dataKey={line.key}
                  name={line.name}
                  stroke={line.color}
                  strokeWidth={2}
                  dot={false}
                  connectNulls={false}
                  isAnimationActive={false}
                />
              ))}
            </LineChart>
          </ResponsiveContainer>
        </div>

        {/* GRAPH LEGEND */}
        <div className="flex justify-center items-center gap-5 flex-wrap mt-4">
          {chartLines
            .filter(
              (line) => activeFilter === "all" || activeFilter === line.key,
            )
            .map((line) => (
              <div key={line.key} className="flex items-center gap-1.5">
                <span
                  className="w-2 h-2 rounded-sm"
                  style={{ backgroundColor: line.color }}
                />

                <span className="text-[10px] text-gray-600">
                  {line.name} ({metrics[line.key]?.usage ?? 0}%)
                </span>
              </div>
            ))}
        </div>
      </section>
    </div>
  );
}

export default Dashboard;
