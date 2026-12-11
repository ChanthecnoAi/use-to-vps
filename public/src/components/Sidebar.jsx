import { LayoutDashboard, Folder, Database, Server, LogOut } from "lucide-react";
import { useNavigate, useLocation } from "react-router-dom";

import LogoChanthecno from "../assets/chanthecno.png";

const menuItems = [
  { name: "Dashboard", icon: LayoutDashboard, path: "/" },
  { name: "Project", icon: Folder, path: "/project" },
  { name: "Database", icon: Database, path: "/database" },
  { name: "Server", icon: Server, path: "/server" },
];

function Sidebar({ onLogout }) {
  const navigate = useNavigate();
  const location = useLocation();

  return (
    <aside
      className="
            fixed top-0 left-0
            w-[212px] h-screen
            bg-[#111827] text-white
            flex flex-col
            z-50 shrink-0
        "
    >
      {/* Logo */}
      <div className="h-[74px] min-h-[74px] flex items-center px-5 border-b border-white/10">
        <div className="flex items-center gap-3">
          <img
            src={LogoChanthecno}
            alt="ChanThecno"
            className="w-9 h-9 object-contain"
          />

          <span className="text-[15px] font-semibold tracking-tight">
            UseTo VPS
          </span>
        </div>
      </div>

      {/* Navigation */}
      <nav className="flex flex-col gap-1 px-3 py-4">
        {menuItems.map((item) => {
          const Icon = item.icon;

          const isActive = location.pathname === item.path;

          return (
            <button
              key={item.name}
              onClick={() => navigate(item.path)}
              className={`
                                relative flex items-center gap-3
                                w-full px-3 py-2.5 rounded-md
                                text-[13px] text-left
                                transition-all duration-200

                                ${
                                  isActive
                                    ? "bg-[#202b40] text-white"
                                    : "text-gray-400 hover:bg-white/5 hover:text-white"
                                }
                            `}
            >
              {isActive && (
                <span
                  className="
                                    absolute left-[-12px] top-0
                                    h-full w-[3px]
                                    bg-indigo-500 rounded-r
                                "
                />
              )}

              <Icon size={17} strokeWidth={1.7} />

              <span>{item.name}</span>
            </button>
          );
        })}
      </nav>

      <div className="mt-auto px-3 py-4 border-t border-white/10">
        <button
          onClick={onLogout}
          className="flex items-center gap-3 w-full px-3 py-2.5 rounded-md text-[13px] text-left text-gray-400 hover:bg-white/5 hover:text-white transition-all duration-200"
        >
          <LogOut size={17} strokeWidth={1.7} />
          <span>Logout</span>
        </button>
      </div>
    </aside>
  );
}

export default Sidebar;
