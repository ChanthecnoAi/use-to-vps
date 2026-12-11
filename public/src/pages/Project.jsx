import { useEffect, useState } from "react";
import {
  FolderGit2,
  GitBranch,
  Search,
  RefreshCw,
  Trash2,
  Plus,
  HardDrive,
  X,
  Link2,
  AlertCircle,
  ExternalLink,
  LoaderCircle,
  CheckCircle2,
  ArrowRight,
  Lock,
  Globe,
  Rocket,
  FileText,
} from "lucide-react";
import { apiFetch, readError } from "../lib/api";

const API = "/api/github";
const GitHubIcon = GitBranch;

const statusTones = {
  ok: "bg-emerald-500/10 text-emerald-400",
  bad: "bg-red-500/10 text-red-400",
  busy: "bg-blue-500/10 text-blue-400",
  info: "bg-slate-500/10 text-slate-300",
  warn: "bg-amber-500/10 text-amber-400",
};

const isActive = (project) =>
  project.deployment?.status === "queued" ||
  project.deployment?.status === "building";

function statusInfo(project) {
  const status = project.deployment?.status;

  if (status === "running") return { label: "Running", tone: "ok" };
  if (status === "failed") return { label: "Failed", tone: "bad" };
  if (status === "queued") return { label: "Queued", tone: "busy" };
  if (status === "building") return { label: "Building", tone: "busy" };
  if (project.repository) return { label: "Connected", tone: "info" };

  return { label: "Not Connected", tone: "warn" };
}

function Project() {
  const [projects, setProjects] = useState([]);
  const [repositories, setRepositories] = useState([]);
  const [search, setSearch] = useState("");
  const [repoSearch, setRepoSearch] = useState("");
  const [showCreate, setShowCreate] = useState(false);
  const [showConnect, setShowConnect] = useState(false);
  const [projectName, setProjectName] = useState("");
  const [description, setDescription] = useState("");
  const [selectedProject, setSelectedProject] = useState(null);
  const [selectedRepository, setSelectedRepository] = useState(null);
  const [githubConnected, setGithubConnected] = useState(false);
  const [loading, setLoading] = useState(false);
  const [checking, setChecking] = useState(true);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");
  const [deployEnabled, setDeployEnabled] = useState(false);
  const [port, setPort] = useState("3000");
  const [logsProject, setLogsProject] = useState(null);
  const [logText, setLogText] = useState("");

  const loadRepositories = async () => {
    setLoading(true);
    setError("");

    try {
      const response = await apiFetch(`${API}/repositories`);

      if (response.status === 409) {
        setGithubConnected(false);
        setRepositories([]);
        return false;
      }

      if (!response.ok) {
        throw new Error("Gagal mengambil repository GitHub.");
      }

      const data = await response.json();

      setRepositories(data.repositories || []);
      setGithubConnected(true);
      return true;
    } catch (err) {
      setError(err.message || "Terjadi kesalahan koneksi.");
      return false;
    } finally {
      setLoading(false);
    }
  };

  const loadProjects = async () => {
    try {
      const response = await apiFetch("/api/projects");

      if (!response.ok) {
        throw new Error(await readError(response, "Gagal memuat project."));
      }

      const data = await response.json();

      setProjects(data.projects || []);
      setDeployEnabled(Boolean(data.deploy_enabled));
    } catch (err) {
      setError(err.message || "Terjadi kesalahan koneksi.");
    }
  };

  const hasActiveDeploy = projects.some(isActive);

  useEffect(() => {
    if (!hasActiveDeploy) return undefined;

    const timer = setInterval(loadProjects, 3000);
    return () => clearInterval(timer);
  }, [hasActiveDeploy]);

  useEffect(() => {
    if (!logsProject) return undefined;

    const fetchLogs = async () => {
      try {
        const response = await apiFetch(`/api/projects/${logsProject.id}/logs`);
        if (response.ok) setLogText(await response.text());
      } catch {
        // abaikan; percobaan berikutnya akan mengulang
      }
    };

    fetchLogs();
    const timer = setInterval(fetchLogs, 3000);
    return () => clearInterval(timer);
  }, [logsProject]);

  useEffect(() => {
    const initialize = async () => {
      const params = new URLSearchParams(window.location.search);
      const connected = params.get("github") === "connected";

      if (connected) {
        setSuccess("GitHub berhasil dihubungkan.");
        window.history.replaceState({}, "", "/project");
      }

      await Promise.all([loadRepositories(), loadProjects()]);
      setChecking(false);
    };

    initialize();
  }, []);

  const connectGitHub = () => {
    window.location.href = `${API}/connect`;
  };

  const createProject = async (e) => {
    e.preventDefault();

    const name = projectName.trim();
    if (!name) return;

    try {
      const response = await apiFetch("/api/projects", {
        method: "POST",
        body: JSON.stringify({ name, description: description.trim() }),
      });

      if (!response.ok) {
        setError(await readError(response, "Gagal membuat project."));
        return;
      }

      await loadProjects();
      setProjectName("");
      setDescription("");
      setError("");
      setShowCreate(false);
    } catch {
      setError("Tidak dapat terhubung ke server.");
    }
  };

  const openConnect = async (project) => {
    setSelectedProject(project);
    setSelectedRepository(null);
    setPort(String(project.port || 3000));
    setRepoSearch("");
    setError("");
    setShowConnect(true);

    if (!githubConnected) {
      await loadRepositories();
    }
  };

  const saveRepository = async () => {
    if (!selectedProject || !selectedRepository) return;

    try {
      const response = await apiFetch(
        `/api/projects/${selectedProject.id}/repository`,
        {
          method: "PUT",
          body: JSON.stringify({
            full_name: selectedRepository.full_name,
            port: Number(port) || 3000,
          }),
        },
      );

      if (!response.ok) {
        setError(await readError(response, "Gagal menghubungkan repository."));
        return;
      }

      await loadProjects();
      setShowConnect(false);
      setSelectedProject(null);
      setSelectedRepository(null);
      setError("");
      setSuccess("Repository berhasil dihubungkan ke project.");
    } catch {
      setError("Tidak dapat terhubung ke server.");
    }
  };

  const deployProject = async (project) => {
    setError("");

    try {
      const response = await apiFetch(`/api/projects/${project.id}/deploy`, {
        method: "POST",
      });

      if (!response.ok) {
        setError(await readError(response, "Gagal memulai deploy."));
        return;
      }

      await loadProjects();
      setSuccess(`Deploy ${project.name} dimulai.`);
    } catch {
      setError("Tidak dapat terhubung ke server.");
    }
  };

  const openLogs = (project) => {
    setLogText("");
    setLogsProject(project);
  };

  const deleteProject = async (project) => {
    if (
      !window.confirm(
        `Hapus project "${project.name}"? Container dan image Docker-nya ikut dihapus.`,
      )
    )
      return;

    try {
      const response = await apiFetch(`/api/projects/${project.id}`, {
        method: "DELETE",
      });

      if (!response.ok) {
        setError(await readError(response, "Gagal menghapus project."));
        return;
      }

      await loadProjects();
    } catch {
      setError("Tidak dapat terhubung ke server.");
    }
  };

  const filteredProjects = projects.filter((project) =>
    project.name.toLowerCase().includes(search.toLowerCase()),
  );

  const filteredRepositories = repositories.filter((repository) =>
    repository.full_name.toLowerCase().includes(repoSearch.toLowerCase()),
  );

  if (checking) {
    return (
      <div className="min-h-screen bg-[#080d18] text-white flex items-center justify-center">
        <div className="text-center">
          <LoaderCircle
            size={30}
            className="animate-spin mx-auto text-blue-400 mb-4"
          />
          <p className="text-sm text-slate-400">
            Checking GitHub connection...
          </p>
        </div>
      </div>
    );
  }

  if (!githubConnected) {
    return (
      <div className="min-h-screen bg-[#080d18] text-white px-8 py-8">
        <div className="max-w-[1200px] mx-auto">
          <div className="flex items-center gap-2 text-xs text-slate-500 mb-10">
            <span>Workspace</span>
            <span>/</span>
            <span className="text-blue-400">Projects</span>
          </div>

          <div className="min-h-[70vh] flex items-center justify-center">
            <div className="max-w-lg w-full text-center">
              <div className="w-20 h-20 rounded-2xl bg-[#111a2a] border border-[#263247] flex items-center justify-center mx-auto mb-7">
                <GitHubIcon size={38} className="text-white" />
              </div>

              <h1 className="text-2xl font-semibold tracking-tight">
                Connect your GitHub account
              </h1>

              <p className="text-sm text-slate-400 leading-7 mt-4">
                Connect your GitHub account to import repositories and deploy
                your projects directly to your VPS.
              </p>

              <button
                onClick={connectGitHub}
                className="mt-8 w-full sm:w-auto inline-flex items-center justify-center gap-3 px-7 py-3.5 rounded-lg bg-white text-black hover:bg-slate-200 font-medium text-sm transition"
              >
                <GitHubIcon size={18} />
                Connect GitHub
                <ArrowRight size={16} />
              </button>

              {error && (
                <div className="mt-6 flex items-center justify-center gap-2 text-sm text-red-400">
                  <AlertCircle size={16} />
                  {error}
                </div>
              )}

              <button
                onClick={async () => {
                  const connected = await loadRepositories();
                  if (!connected) setError("GitHub belum terhubung.");
                }}
                className="mt-5 block mx-auto text-xs text-slate-500 hover:text-white transition"
              >
                Already connected? Check again
              </button>

              <div className="grid grid-cols-2 gap-3 mt-12 text-left">
                <div className="p-4 rounded-xl bg-[#101827] border border-[#1e2a3d]">
                  <Lock size={18} className="text-blue-400 mb-3" />
                  <p className="text-xs font-medium">Secure Connection</p>
                  <p className="text-[11px] text-slate-500 mt-1">
                    Access through GitHub App permissions.
                  </p>
                </div>

                <div className="p-4 rounded-xl bg-[#101827] border border-[#1e2a3d]">
                  <HardDrive size={18} className="text-blue-400 mb-3" />
                  <p className="text-xs font-medium">Your VPS</p>
                  <p className="text-[11px] text-slate-500 mt-1">
                    Manage deployments on your own server.
                  </p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    );
  }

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
              onClick={async () => {
                await loadProjects();
                const connected = await loadRepositories();
                if (!connected) setError("GitHub connection is unavailable.");
              }}
              className="flex items-center gap-2 px-4 py-2.5 rounded-lg border border-[#263247] bg-[#111a2a] hover:bg-[#182438] text-sm text-slate-300 transition"
            >
              <RefreshCw size={15} />
              Refresh
            </button>

            <button
              onClick={() => {
                setError("");
                setShowCreate(true);
              }}
              className="flex items-center gap-2 px-4 py-2.5 rounded-lg bg-blue-600 hover:bg-blue-500 text-sm font-medium transition"
            >
              <Plus size={17} />
              Create Project
            </button>
          </div>
        </div>

        {success && (
          <div className="mb-5 flex items-center justify-between rounded-lg border border-emerald-500/20 bg-emerald-500/5 px-4 py-3 text-sm text-emerald-400">
            <div className="flex items-center gap-2">
              <CheckCircle2 size={17} />
              {success}
            </div>
            <button onClick={() => setSuccess("")}>
              <X size={16} />
            </button>
          </div>
        )}

        {error && (
          <div className="mb-5 flex items-center gap-2 rounded-lg border border-red-500/20 bg-red-500/5 px-4 py-3 text-sm text-red-400">
            <AlertCircle size={17} />
            {error}
          </div>
        )}

        <div className="grid grid-cols-4 gap-4 mb-8">
          {[
            {
              label: "Total Projects",
              value: projects.length,
              icon: FolderGit2,
            },
            {
              label: "Connected Repositories",
              value: projects.filter((p) => p.repository).length,
              icon: GitBranch,
            },
            {
              label: "Available Repositories",
              value: repositories.length,
              icon: GitHubIcon,
            },
            { label: "GitHub Status", value: "Connected", icon: HardDrive },
          ].map((item) => {
            const Icon = item.icon;

            return (
              <div
                key={item.label}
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
                  <th className="px-5 py-4 font-medium">Language</th>
                  <th className="px-5 py-4 font-medium">Status</th>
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
                        <div className="w-10 h-10 rounded-lg bg-blue-500/10 flex items-center justify-center">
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
                        <a
                          href={project.repository_url}
                          target="_blank"
                          rel="noreferrer"
                          className="flex items-center gap-2 text-xs text-blue-400 hover:text-blue-300"
                        >
                          <GitBranch size={14} />
                          {project.repository}
                          <ExternalLink size={12} />
                        </a>
                      ) : (
                        <span className="text-xs text-slate-600">
                          No repository
                        </span>
                      )}
                    </td>

                    <td className="px-5 py-5 text-xs text-slate-400">
                      {project.branch || "—"}
                    </td>
                    <td className="px-5 py-5 text-xs text-slate-400">
                      {project.language || "—"}
                    </td>

                    <td className="px-5 py-5">
                      {(() => {
                        const info = statusInfo(project);

                        return (
                          <>
                            <span
                              title={project.deployment?.error || ""}
                              className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-md text-[10px] ${statusTones[info.tone]}`}
                            >
                              <span className="w-1.5 h-1.5 rounded-full bg-current" />
                              {info.label}
                            </span>
                            {project.deployment?.status === "running" && (
                              <p className="text-[10px] text-slate-500 mt-1.5">
                                127.0.0.1:{project.host_port}
                              </p>
                            )}
                            {project.deployment?.status === "failed" &&
                              project.deployment?.error && (
                                <p className="text-[10px] text-red-400/80 mt-1.5 max-w-[220px] truncate">
                                  {project.deployment.error}
                                </p>
                              )}
                          </>
                        );
                      })()}
                    </td>

                    <td className="px-5 py-5">
                      <div className="flex items-center justify-end gap-2">
                        <button
                          onClick={() => openConnect(project)}
                          title="Connect Repository"
                          className="p-2 rounded-lg text-slate-400 hover:text-blue-400 hover:bg-blue-500/10 transition"
                        >
                          <Link2 size={16} />
                        </button>
                        <button
                          onClick={() => deployProject(project)}
                          title={
                            deployEnabled
                              ? "Deploy"
                              : "Deploy nonaktif (set DEPLOY_ENABLED=true)"
                          }
                          disabled={
                            !project.repository ||
                            !deployEnabled ||
                            isActive(project)
                          }
                          className="p-2 rounded-lg text-slate-400 hover:text-emerald-400 hover:bg-emerald-500/10 disabled:opacity-30 transition"
                        >
                          <Rocket size={16} />
                        </button>
                        <button
                          onClick={() => openLogs(project)}
                          title="Deploy Logs"
                          disabled={!project.deployment}
                          className="p-2 rounded-lg text-slate-400 hover:text-blue-400 hover:bg-blue-500/10 disabled:opacity-30 transition"
                        >
                          <FileText size={16} />
                        </button>
                        <button
                          onClick={() => deleteProject(project)}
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
      </div>

      {showCreate && (
        <div className="fixed inset-0 z-[100] bg-black/70 flex items-center justify-center p-5">
          <form
            onSubmit={createProject}
            className="w-full max-w-md bg-[#111a2a] border border-[#263247] rounded-2xl p-6 shadow-2xl"
          >
            <div className="flex items-center justify-between mb-6">
              <h2 className="text-lg font-semibold">Create Project</h2>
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

            {error && <p className="text-xs text-red-400 mb-4">{error}</p>}

            <div className="flex justify-end gap-3">
              <button
                type="button"
                onClick={() => setShowCreate(false)}
                className="px-4 py-2.5 rounded-lg text-sm text-slate-400"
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
          <div className="w-full max-w-xl bg-[#111a2a] border border-[#263247] rounded-2xl p-6 shadow-2xl">
            <div className="flex items-center justify-between mb-5">
              <div>
                <h2 className="text-lg font-semibold">
                  Select GitHub Repository
                </h2>
                <p className="text-xs text-slate-500 mt-1">
                  Choose a repository for {selectedProject?.name}.
                </p>
              </div>
              <button
                onClick={() => setShowConnect(false)}
                className="p-2 rounded-lg hover:bg-white/5 text-slate-400"
              >
                <X size={18} />
              </button>
            </div>

            {!githubConnected ? (
              <div className="py-10 text-center">
                <GitHubIcon size={35} className="mx-auto text-slate-500 mb-4" />
                <p className="text-sm text-slate-300 mb-2">
                  GitHub is not connected.
                </p>
                <button
                  onClick={connectGitHub}
                  className="mt-3 px-4 py-2.5 rounded-lg bg-blue-600 hover:bg-blue-500 text-sm"
                >
                  Connect GitHub
                </button>
              </div>
            ) : (
              <>
                <div className="relative mb-4">
                  <Search
                    size={15}
                    className="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500"
                  />
                  <input
                    value={repoSearch}
                    onChange={(e) => setRepoSearch(e.target.value)}
                    placeholder="Search GitHub repositories..."
                    className="w-full bg-[#0b1220] border border-[#263247] rounded-lg pl-9 pr-3 py-3 text-sm outline-none focus:border-blue-500"
                  />
                </div>

                {loading ? (
                  <div className="py-12 text-center text-slate-400">
                    <LoaderCircle
                      size={25}
                      className="animate-spin mx-auto mb-3"
                    />
                    <p className="text-xs">Loading repositories...</p>
                  </div>
                ) : error ? (
                  <div className="py-8 text-center">
                    <AlertCircle
                      size={25}
                      className="mx-auto text-red-400 mb-3"
                    />
                    <p className="text-sm text-red-400">{error}</p>
                    <button
                      onClick={loadRepositories}
                      className="mt-4 px-4 py-2 rounded-lg bg-[#1b2940] text-xs"
                    >
                      Try Again
                    </button>
                  </div>
                ) : (
                  <div className="max-h-[340px] overflow-y-auto space-y-2">
                    {filteredRepositories.map((repo) => (
                      <button
                        key={repo.id}
                        onClick={() => setSelectedRepository(repo)}
                        className={`w-full flex items-center justify-between gap-3 p-4 rounded-lg border text-left transition ${selectedRepository?.id === repo.id ? "border-blue-500 bg-blue-500/10" : "border-[#263247] bg-[#0b1220] hover:border-slate-500"}`}
                      >
                        <div className="min-w-0">
                          <p className="text-sm font-medium truncate">
                            {repo.full_name}
                          </p>
                          <p className="text-xs text-slate-500 mt-1">
                            {repo.language || "Unknown"} · {repo.default_branch}{" "}
                            · {repo.private ? "Private" : "Public"}
                          </p>
                        </div>
                        {selectedRepository?.id === repo.id && (
                          <CheckCircle2
                            size={18}
                            className="text-blue-400 shrink-0"
                          />
                        )}
                      </button>
                    ))}

                    {filteredRepositories.length === 0 && (
                      <div className="py-10 text-center text-xs text-slate-500">
                        No repositories found.
                      </div>
                    )}
                  </div>
                )}

                <div className="mt-4 flex items-center gap-3">
                  <label
                    htmlFor="container-port"
                    className="text-xs text-slate-400 shrink-0"
                  >
                    Port aplikasi di container
                  </label>
                  <input
                    id="container-port"
                    type="number"
                    min="1"
                    max="65535"
                    value={port}
                    onChange={(e) => setPort(e.target.value)}
                    className="w-24 bg-[#0b1220] border border-[#263247] rounded-lg px-3 py-2 text-xs outline-none focus:border-blue-500"
                  />
                </div>

                <div className="flex justify-between items-center gap-3 mt-6">
                  <button
                    onClick={loadRepositories}
                    disabled={loading}
                    className="flex items-center gap-2 px-3 py-2.5 rounded-lg text-xs text-slate-400 hover:bg-white/5 disabled:opacity-40"
                  >
                    <RefreshCw size={14} />
                    Refresh
                  </button>

                  <div className="flex gap-3">
                    <button
                      onClick={() => setShowConnect(false)}
                      className="px-4 py-2.5 rounded-lg text-sm text-slate-400 hover:bg-white/5"
                    >
                      Cancel
                    </button>
                    <button
                      onClick={saveRepository}
                      disabled={!selectedRepository}
                      className="px-4 py-2.5 rounded-lg bg-blue-600 hover:bg-blue-500 text-sm font-medium disabled:opacity-40"
                    >
                      Connect Repository
                    </button>
                  </div>
                </div>
              </>
            )}
          </div>
        </div>
      )}

      {logsProject && (
        <div className="fixed inset-0 z-[100] bg-black/70 flex items-center justify-center p-5">
          <div className="w-full max-w-3xl bg-[#111a2a] border border-[#263247] rounded-2xl p-6 shadow-2xl">
            <div className="flex items-center justify-between mb-4">
              <h2 className="text-lg font-semibold">
                Deploy Logs — {logsProject.name}
              </h2>
              <button
                onClick={() => setLogsProject(null)}
                className="p-2 rounded-lg hover:bg-white/5 text-slate-400"
              >
                <X size={18} />
              </button>
            </div>

            <pre className="h-[420px] overflow-auto whitespace-pre-wrap break-all bg-[#0b1220] border border-[#263247] rounded-lg p-4 text-[11px] leading-5 text-slate-300">
              {logText || "Belum ada log."}
            </pre>
          </div>
        </div>
      )}
    </div>
  );
}

export default Project;
