import { useState } from "react";
import {
  FolderGit2,
  FolderPlus,
  GitBranch,
  Search,
  MoreHorizontal,
  RefreshCw,
  Settings2,
  Trash2,
  ExternalLink,
  Code2,
  Clock3,
  X,
  Check,
  Plus,
  Terminal,
  HardDrive,
  ArrowUpRight,
  Folder,
  Link2,
  AlertCircle,
} from "lucide-react";

function Project() {
  const [projects, setProjects] = useState([
    {
      id: 1,
      name: "use-to-vps",
      description: "VPS monitoring and management dashboard",
      path: "/opt/chanthecno/projects/use-to-vps",
      repository: "candripanjaitan16/use-to-vps",
      branch: "main",
      status: "Connected",
      language: "Go",
      updated: "Active project",
    },
    {
      id: 2,
      name: "thecnomino",
      description: "AI Customer Service Platform",
      path: "/opt/chanthecno/projects/thecnomino",
      repository: "",
      branch: "",
      status: "Not Connected",
      language: "Go",
      updated: "Not synchronized",
    },
  ]);

  const [search, setSearch] = useState("");
  const [showCreate, setShowCreate] = useState(false);
  const [showConnect, setShowConnect] = useState(false);
  const [selectedProject, setSelectedProject] = useState(null);
  const [projectName, setProjectName] = useState("");
  const [description, setDescription] = useState("");
  const [repository, setRepository] = useState("");

  const filteredProjects = projects.filter((project) =>
    project.name.toLowerCase().includes(search.toLowerCase()),
  );

  const createProject = (e) => {
    e.preventDefault();

    if (!projectName.trim()) return;

    const newProject = {
      id: Date.now(),
      name: projectName.trim(),
      description: description.trim() || "No description provided",
      path: `/opt/chanthecno/projects/${projectName.trim()}`,
      repository: "",
      branch: "",
      status: "Not Connected",
      language: "Unknown",
      updated: "Just created",
    };

    setProjects((current) => [newProject, ...current]);
    setProjectName("");
    setDescription("");
    setShowCreate(false);
  };

  const connectRepository = (e) => {
    e.preventDefault();

    if (!selectedProject || !repository.trim()) return;

    setProjects((current) =>
      current.map((project) =>
        project.id === selectedProject.id
          ? {
              ...project,
              repository: repository.trim(),
              branch: "main",
              status: "Connected",
              updated: "Repository configured",
            }
          : project,
      ),
    );

    setRepository("");
    setSelectedProject(null);
    setShowConnect(false);
  };

  const openConnect = (project) => {
    setSelectedProject(project);
    setRepository(project.repository);
    setShowConnect(true);
  };

  const deleteProject = (id) => {
    const confirmed = window.confirm(
      "Are you sure you want to remove this project from the dashboard?",
    );

    if (!confirmed) return;

    setProjects((current) => current.filter((project) => project.id !== id));
  };

  return (
    <div className="min-h-screen bg-[#080d18] text-white px-8 py-8">
      <div className="max-w-[1600px] mx-auto">
        <div className="flex items-center justify-between mb-9">
          <div>
            <div className="flex items-center gap-2 text-xs text-slate-500 mb-3">
              <span>Workspace</span>
              <span>/</span>
              <span className="text-blue-400">Projects</span>
            </div>

            <h1 className="text-2xl font-semibold tracking-tight">
              Project Manager
            </h1>

            <p className="text-sm text-slate-500 mt-2">
              Manage your projects, repositories and source code.
            </p>
          </div>

          <div className="flex items-center gap-3">
            <button
              onClick={() => setShowConnect(true)}
              className="flex items-center gap-2 px-4 py-2.5 rounded-lg border border-[#263247] bg-[#111a2a] hover:bg-[#182438] text-sm text-slate-300 transition"
            >
              <GitBranch size={16} />
              Connect GitHub
            </button>

            <button
              onClick={() => setShowCreate(true)}
              className="flex items-center gap-2 px-4 py-2.5 rounded-lg bg-blue-600 hover:bg-blue-500 text-sm font-medium transition"
            >
              <Plus size={17} />
              Create Project
            </button>
          </div>
        </div>

        <div className="grid grid-cols-4 gap-4 mb-8">
          {[
            {
              label: "Total Projects",
              value: projects.length,
              icon: FolderGit2,
            },
            {
              label: "Connected Repositories",
              value: projects.filter((p) => p.status === "Connected").length,
              icon: GitBranch,
            },
            {
              label: "Active Branches",
              value: projects.filter((p) => p.branch).length,
              icon: GitBranch,
            },
            {
              label: "Project Workspace",
              value: "Available",
              icon: HardDrive,
            },
          ].map((item, index) => {
            const Icon = item.icon;

            return (
              <div
                key={index}
                className="bg-[#101827] border border-[#1e2a3d] rounded-xl p-5"
              >
                <div className="flex items-center justify-between">
                  <p className="text-xs text-slate-500">{item.label}</p>
                  <Icon size={17} className="text-slate-500" />
                </div>

                <h2 className="text-xl font-semibold mt-4">{item.value}</h2>
              </div>
            );
          })}
        </div>

        <div className="bg-[#101827] border border-[#1e2a3d] rounded-xl">
          <div className="p-5 border-b border-[#1e2a3d] flex items-center justify-between">
            <div>
              <h2 className="font-medium text-sm">All Projects</h2>
              <p className="text-xs text-slate-500 mt-1">
                Manage your VPS project directories.
              </p>
            </div>

            <div className="relative">
              <Search
                size={15}
                className="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500"
              />

              <input
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                placeholder="Search projects..."
                className="w-64 bg-[#0b1220] border border-[#263247] rounded-lg pl-9 pr-3 py-2 text-xs outline-none focus:border-blue-500"
              />
            </div>
          </div>

          <div className="overflow-x-auto">
            <table className="w-full text-left">
              <thead>
                <tr className="text-[11px] uppercase tracking-wider text-slate-500 border-b border-[#1e2a3d]">
                  <th className="px-5 py-4 font-medium">Project</th>
                  <th className="px-5 py-4 font-medium">Repository</th>
                  <th className="px-5 py-4 font-medium">Branch</th>
                  <th className="px-5 py-4 font-medium">Status</th>
                  <th className="px-5 py-4 font-medium">Location</th>
                  <th className="px-5 py-4 font-medium text-right">Actions</th>
                </tr>
              </thead>

              <tbody>
                {filteredProjects.map((project) => (
                  <tr
                    key={project.id}
                    className="border-b border-[#1e2a3d] last:border-0 hover:bg-[#151f30] transition"
                  >
                    <td className="px-5 py-5">
                      <div className="flex items-center gap-3">
                        <div className="w-10 h-10 rounded-lg bg-blue-500/10 border border-blue-500/10 flex items-center justify-center">
                          <FolderGit2 size={19} className="text-blue-400" />
                        </div>

                        <div>
                          <p className="text-sm font-medium">{project.name}</p>
                          <p className="text-xs text-slate-500 mt-1">
                            {project.description}
                          </p>
                        </div>
                      </div>
                    </td>

                    <td className="px-5 py-5">
                      {project.repository ? (
                        <div className="flex items-center gap-2 text-xs text-slate-300">
                          <GitBranch size={14} className="text-slate-500" />
                          {project.repository}
                        </div>
                      ) : (
                        <span className="text-xs text-slate-600">
                          No repository
                        </span>
                      )}
                    </td>

                    <td className="px-5 py-5">
                      {project.branch ? (
                        <div className="flex items-center gap-2 text-xs text-slate-400">
                          <GitBranch size={14} />
                          {project.branch}
                        </div>
                      ) : (
                        <span className="text-xs text-slate-600">—</span>
                      )}
                    </td>

                    <td className="px-5 py-5">
                      <span
                        className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-md text-[10px] ${
                          project.status === "Connected"
                            ? "bg-emerald-500/10 text-emerald-400"
                            : "bg-amber-500/10 text-amber-400"
                        }`}
                      >
                        <span className="w-1.5 h-1.5 rounded-full bg-current" />
                        {project.status}
                      </span>
                    </td>

                    <td className="px-5 py-5">
                      <div className="flex items-center gap-2 text-xs text-slate-500">
                        <Folder size={14} />
                        {project.path}
                      </div>
                    </td>

                    <td className="px-5 py-5">
                      <div className="flex items-center justify-end gap-2">
                        <button
                          onClick={() => openConnect(project)}
                          title="Connect Git"
                          className="p-2 rounded-lg text-slate-400 hover:text-blue-400 hover:bg-blue-500/10 transition"
                        >
                          <Link2 size={16} />
                        </button>

                        <button
                          title="Git Pull"
                          disabled={!project.repository}
                          className="p-2 rounded-lg text-slate-400 hover:text-emerald-400 hover:bg-emerald-500/10 disabled:opacity-30 transition"
                        >
                          <RefreshCw size={16} />
                        </button>

                        <button
                          title="Project Settings"
                          className="p-2 rounded-lg text-slate-400 hover:text-white hover:bg-white/5 transition"
                        >
                          <Settings2 size={16} />
                        </button>

                        <button
                          onClick={() => deleteProject(project.id)}
                          title="Remove Project"
                          className="p-2 rounded-lg text-slate-400 hover:text-red-400 hover:bg-red-500/10 transition"
                        >
                          <Trash2 size={16} />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}

                {filteredProjects.length === 0 && (
                  <tr>
                    <td colSpan="6" className="py-20 text-center">
                      <FolderGit2
                        size={35}
                        className="mx-auto text-slate-600 mb-4"
                      />
                      <p className="text-sm text-slate-400">
                        No projects found
                      </p>
                      <p className="text-xs text-slate-600 mt-2">
                        Create a new project to get started.
                      </p>
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>

          <div className="px-5 py-4 border-t border-[#1e2a3d] flex items-center justify-between">
            <p className="text-xs text-slate-500">
              Showing {filteredProjects.length} of {projects.length} projects
            </p>

            <div className="flex items-center gap-2 text-xs text-slate-500">
              <HardDrive size={14} />
              VPS Workspace
            </div>
          </div>
        </div>

        <div className="grid grid-cols-2 gap-4 mt-6">
          <div className="bg-[#101827] border border-[#1e2a3d] rounded-xl p-5">
            <div className="flex items-center gap-3 mb-3">
              <Terminal size={17} className="text-blue-400" />
              <h3 className="text-sm font-medium">Git Integration</h3>
            </div>

            <p className="text-xs text-slate-500 leading-relaxed">
              Connect your GitHub repositories and manage source code directly
              from your VPS workspace.
            </p>
          </div>

          <div className="bg-[#101827] border border-[#1e2a3d] rounded-xl p-5">
            <div className="flex items-center gap-3 mb-3">
              <HardDrive size={17} className="text-emerald-400" />
              <h3 className="text-sm font-medium">Project Storage</h3>
            </div>

            <p className="text-xs text-slate-500 leading-relaxed">
              All projects will be organized inside a dedicated VPS directory.
            </p>
          </div>
        </div>
      </div>

      {showCreate && (
        <div className="fixed inset-0 z-[100] bg-black/70 flex items-center justify-center p-5">
          <form
            onSubmit={createProject}
            className="w-full max-w-md bg-[#111a2a] border border-[#263247] rounded-2xl p-6 shadow-2xl"
          >
            <div className="flex items-center justify-between mb-6">
              <div>
                <h2 className="text-lg font-semibold">Create Project</h2>
                <p className="text-xs text-slate-500 mt-1">
                  Create a new project workspace.
                </p>
              </div>

              <button
                type="button"
                onClick={() => setShowCreate(false)}
                className="p-2 rounded-lg hover:bg-white/5 text-slate-400"
              >
                <X size={18} />
              </button>
            </div>

            <label className="block text-xs text-slate-400 mb-2">
              Project Name
            </label>

            <input
              value={projectName}
              onChange={(e) => setProjectName(e.target.value)}
              placeholder="my-project"
              required
              pattern="[A-Za-z0-9_-]+"
              title="Use letters, numbers, hyphens, and underscores only."
              className="w-full bg-[#0b1220] border border-[#263247] rounded-lg px-3 py-3 text-sm outline-none focus:border-blue-500 mb-5"
            />

            <label className="block text-xs text-slate-400 mb-2">
              Description
            </label>

            <textarea
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="Describe your project..."
              rows="3"
              className="w-full resize-none bg-[#0b1220] border border-[#263247] rounded-lg px-3 py-3 text-sm outline-none focus:border-blue-500 mb-5"
            />

            <div className="flex items-center gap-2 p-3 rounded-lg bg-blue-500/5 border border-blue-500/10 mb-6">
              <Folder size={16} className="text-blue-400" />
              <div>
                <p className="text-[11px] text-slate-400">Project location</p>
                <p className="text-xs text-slate-300 mt-1">
                  /opt/chanthecno/projects/{projectName || "project-name"}
                </p>
              </div>
            </div>

            <div className="flex justify-end gap-3">
              <button
                type="button"
                onClick={() => setShowCreate(false)}
                className="px-4 py-2.5 rounded-lg text-sm text-slate-400 hover:bg-white/5"
              >
                Cancel
              </button>

              <button
                type="submit"
                className="px-4 py-2.5 rounded-lg bg-blue-600 hover:bg-blue-500 text-sm font-medium"
              >
                Create Project
              </button>
            </div>
          </form>
        </div>
      )}

      {showConnect && (
        <div className="fixed inset-0 z-[100] bg-black/70 flex items-center justify-center p-5">
          <form
            onSubmit={connectRepository}
            className="w-full max-w-md bg-[#111a2a] border border-[#263247] rounded-2xl p-6 shadow-2xl"
          >
            <div className="flex items-center justify-between mb-6">
              <div>
                <h2 className="text-lg font-semibold">Connect Repository</h2>
                <p className="text-xs text-slate-500 mt-1">
                  Connect a GitHub repository to your project.
                </p>
              </div>

              <button
                type="button"
                onClick={() => {
                  setShowConnect(false);
                  setSelectedProject(null);
                  setRepository("");
                }}
                className="p-2 rounded-lg hover:bg-white/5 text-slate-400"
              >
                <X size={18} />
              </button>
            </div>

            {selectedProject && (
              <div className="mb-5 p-3 rounded-lg bg-[#0b1220] border border-[#263247]">
                <p className="text-[11px] text-slate-500">Selected project</p>
                <p className="text-sm mt-1">{selectedProject.name}</p>
              </div>
            )}

            <label className="block text-xs text-slate-400 mb-2">
              Git Repository URL
            </label>

            <input
              value={repository}
              onChange={(e) => setRepository(e.target.value)}
              placeholder="https://github.com/username/repository.git"
              required
              className="w-full bg-[#0b1220] border border-[#263247] rounded-lg px-3 py-3 text-sm outline-none focus:border-blue-500 mb-5"
            />

            <div className="flex items-start gap-2 p-3 rounded-lg bg-amber-500/5 border border-amber-500/10 mb-6">
              <AlertCircle size={15} className="text-amber-400 mt-0.5" />
              <p className="text-[11px] text-slate-400 leading-relaxed">
                This is currently a frontend preview. Repository cloning and
                authentication will be handled by the Go backend.
              </p>
            </div>

            <div className="flex justify-end gap-3">
              <button
                type="button"
                onClick={() => {
                  setShowConnect(false);
                  setSelectedProject(null);
                  setRepository("");
                }}
                className="px-4 py-2.5 rounded-lg text-sm text-slate-400 hover:bg-white/5"
              >
                Cancel
              </button>

              <button
                type="submit"
                className="px-4 py-2.5 rounded-lg bg-blue-600 hover:bg-blue-500 text-sm font-medium"
              >
                Save Repository
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}

export default Project;
