import { useState } from "react"
import { useNavigate } from "react-router-dom"
import { ArrowLeft, ExternalLink } from "lucide-react"
import InteractiveParticles from "../components/InteractiveParticles"

const TEAM = [
  {
    name: "Gabriel Nery",
    role: "Gerente de Tecnlogia da Informação",
    linkedin: "https://www.linkedin.com/in/gabriel-nery-b87a0b258/",
    avatar: "https://unavatar.io/linkedin/gabriel-nery-b87a0b258",
    initials: "GN",
    gradient: "linear-gradient(135deg, #06b6d4, #3b82f6)",
  },
  {
    name: "Guilherme Oliveira",
    role: "Desenvolvedor",
    linkedin: "https://www.linkedin.com/in/oliveiraguilherme03",
    avatar: "https://unavatar.io/linkedin/oliveiraguilherme03",
    initials: "GO",
    gradient: "linear-gradient(135deg, #a855f7, #ec4899)",
    highlight: true,
  },
  {
    name: "Ricardo Costa",
    role: "Desenvolvedor & Analista de Cibersegurança",
    linkedin: "https://www.linkedin.com/in/termist0r",
    avatar: "https://unavatar.io/linkedin/user:termist0r",
    initials: "RC",
    gradient: "linear-gradient(135deg, #22c55e, #15803d)",
  },
]

function Avatar({ member }) {
  const [failed, setFailed] = useState(false)

  return (
    <div
      className="h-14 w-14 shrink-0 rounded-full p-0.5 shadow-lg sm:h-28 sm:w-28"
      style={{ background: member.gradient }}
    >
      <div className="flex h-full w-full items-center justify-center overflow-hidden rounded-full bg-slate-900">
        {failed ? (
          <span className="text-xs font-bold text-white sm:text-2xl">{member.initials}</span>
        ) : (
          <img
            src={member.avatar}
            alt={member.name}
            onError={() => setFailed(true)}
            className="h-full w-full object-cover"
          />
        )}
      </div>
    </div>
  )
}

function LinkedinIcon({ size = 14 }) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="currentColor">
      <path d="M16 8a6 6 0 0 1 6 6v7h-4v-7a2 2 0 0 0-2-2 2 2 0 0 0-2 2v7h-4v-7a6 6 0 0 1 6-6z" />
      <rect x="2" y="9" width="4" height="12" />
      <circle cx="4" cy="4" r="2" />
    </svg>
  )
}

export function Equipe() {
  const navigate = useNavigate()

  return (
    <div className="relative flex min-h-screen flex-col overflow-hidden bg-gradient-to-br from-slate-950 via-gray-900 to-indigo-950 text-white">
      {/* Fundo de partículas interativo */}
      <InteractiveParticles />

      {/* Glow decorativo */}
      <div className="bg-brand-500/20 pointer-events-none absolute -top-32 left-1/2 h-80 w-80 -translate-x-1/2 rounded-full blur-[100px]" />

      <button
        onClick={() => navigate(-1)}
        className="absolute top-5 left-5 z-20 flex items-center gap-1.5 text-sm font-medium text-slate-400 transition-all hover:-translate-x-0.5 hover:text-white"
      >
        <ArrowLeft size={16} />
        Voltar
      </button>

      {/* ── Hero ── */}
      <div className="relative z-10 flex flex-col items-center px-4 pt-20 pb-10 text-center md:pt-24 md:pb-12">
        <h1 className="animate-float from-brand-400 bg-gradient-to-r to-emerald-400 bg-clip-text text-3xl font-black tracking-wide text-transparent md:text-5xl">
          SEJUSC RH
        </h1>
      </div>

      {/* ── Cards ── */}
      <div className="relative z-10 flex flex-1 flex-col items-center px-4 pb-16">
        <p className="text-brand-400 mb-8 text-xs font-bold tracking-[0.2em] uppercase">Equipe</p>

        <div className="grid w-full max-w-4xl grid-cols-3 gap-2 sm:gap-5">
          {TEAM.map((member) => (
            <div
              key={member.name}
              className="hover:border-brand-400/40 hover:shadow-brand-500/15 flex flex-col items-center rounded-xl border border-white/10 bg-slate-800/40 px-2 py-4 text-center shadow-2xl shadow-black/25 backdrop-blur-md transition-all duration-200 hover:-translate-y-1 sm:rounded-2xl sm:px-6 sm:py-8"
            >
              <Avatar member={member} />

              <h2 className="mt-2 text-[11px] leading-tight font-extrabold text-white sm:mt-4 sm:text-base">
                {member.name}
              </h2>
              <p className="mt-1 mb-2 text-[9px] leading-tight font-medium text-slate-400 sm:mb-5 sm:flex sm:min-h-[2.5rem] sm:items-center sm:text-xs">
                {member.role}
              </p>

              <a
                href={member.linkedin}
                target="_blank"
                rel="noopener noreferrer"
                className="inline-flex w-full items-center justify-center gap-1 rounded-full bg-[#0A66C2] px-1.5 py-1.5 text-[9px] font-bold text-white transition-all hover:bg-[#004182] active:scale-[.98] sm:gap-2 sm:px-4 sm:py-2.5 sm:text-xs"
              >
                <LinkedinIcon size={11} />
                <span className="hidden sm:inline">Ver </span>LinkedIn
                <ExternalLink size={9} className="hidden opacity-70 sm:inline" />
              </a>
            </div>
          ))}
        </div>
      </div>

      {/* ── Rodapé ── */}
      <div className="relative z-10 flex flex-col items-center gap-1 pb-8 text-center">
        <p className="text-xs text-slate-500">
          © {new Date().getFullYear()} GTI · SEJUSC — Todos os direitos reservados
        </p>
        <p className="text-xs font-semibold text-slate-500">
          {"</>"} Desenvolvido pela Gerência de Tecnologia da Informação - GTI
        </p>
      </div>
    </div>
  )
}
