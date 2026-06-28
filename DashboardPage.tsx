import { useEffect, useState } from 'react'
import {
  PieChart, Pie, Cell, Tooltip, ResponsiveContainer,
  AreaChart, Area, XAxis, YAxis, CartesianGrid
} from 'recharts'
import { TrendingUp, TrendingDown, Wallet, BarChart3, Target, AlertCircle } from 'lucide-react'
import { summaryApi } from '../services/api'
import { transactionsApi } from '../services/api'
import type { Summary, Transaction } from '../types'
import { useCurrency } from '../hooks/useCurrency'
import { format, parseISO } from 'date-fns'
import { ptBR } from 'date-fns/locale'

const COLORS = ['#10b981', '#3b82f6', '#f59e0b', '#ef4444', '#8b5cf6', '#06b6d4']

export function DashboardPage() {
  const [summary, setSummary] = useState<Summary | null>(null)
  const [transactions, setTransactions] = useState<Transaction[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const { format: fmt } = useCurrency()

  useEffect(() => {
    Promise.all([summaryApi.get(), transactionsApi.list()])
      .then(([s, t]) => {
        setSummary(s)
        setTransactions(t || [])
      })
      .catch(e => setError(e.message))
      .finally(() => setLoading(false))
  }, [])

  if (loading) return <div className="p-8 text-gray-500">Carregando...</div>
  if (error) return (
    <div className="p-8 flex items-center gap-2 text-red-600">
      <AlertCircle className="w-5 h-5" /> {error}
    </div>
  )
  if (!summary) return null

  // Últimas 6 transações para gráfico de área
  const chartData = [...transactions]
    .slice(0, 30)
    .reverse()
    .reduce((acc: { date: string; receitas: number; despesas: number }[], tx) => {
      const d = format(parseISO(tx.date), 'dd/MM', { locale: ptBR })
      const existing = acc.find(a => a.date === d)
      if (existing) {
        if (tx.type === 'income') existing.receitas += tx.amount
        else existing.despesas += tx.amount
      } else {
        acc.push({
          date: d,
          receitas: tx.type === 'income' ? tx.amount : 0,
          despesas: tx.type === 'expense' ? tx.amount : 0,
        })
      }
      return acc
    }, [])

  const cards = [
    {
      label: 'Saldo Total',
      value: summary.total_balance,
      icon: Wallet,
      color: summary.total_balance >= 0 ? 'text-emerald-600' : 'text-red-600',
      bg: 'bg-emerald-50',
    },
    {
      label: 'Receitas',
      value: summary.total_income,
      icon: TrendingUp,
      color: 'text-blue-600',
      bg: 'bg-blue-50',
    },
    {
      label: 'Despesas',
      value: summary.total_expenses,
      icon: TrendingDown,
      color: 'text-red-600',
      bg: 'bg-red-50',
    },
    {
      label: 'Investido',
      value: summary.total_invested,
      icon: BarChart3,
      color: 'text-purple-600',
      bg: 'bg-purple-50',
    },
  ]

  return (
    <div className="p-8 space-y-6">
      <h1 className="text-2xl font-bold text-gray-900">Dashboard</h1>

      {/* Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
        {cards.map(({ label, value, icon: Icon, color, bg }) => (
          <div key={label} className="bg-white rounded-xl border border-gray-200 p-5">
            <div className="flex items-center justify-between mb-3">
              <span className="text-sm text-gray-500">{label}</span>
              <div className={`${bg} p-2 rounded-lg`}>
                <Icon className={`w-4 h-4 ${color}`} />
              </div>
            </div>
            <p className={`text-2xl font-bold ${color}`}>{fmt(value)}</p>
          </div>
        ))}
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Gráfico de área */}
        <div className="lg:col-span-2 bg-white rounded-xl border border-gray-200 p-6">
          <h2 className="text-base font-semibold text-gray-900 mb-4">Fluxo de Caixa</h2>
          <ResponsiveContainer width="100%" height={220}>
            <AreaChart data={chartData}>
              <defs>
                <linearGradient id="receitas" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="5%" stopColor="#10b981" stopOpacity={0.2} />
                  <stop offset="95%" stopColor="#10b981" stopOpacity={0} />
                </linearGradient>
                <linearGradient id="despesas" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="5%" stopColor="#ef4444" stopOpacity={0.2} />
                  <stop offset="95%" stopColor="#ef4444" stopOpacity={0} />
                </linearGradient>
              </defs>
              <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
              <XAxis dataKey="date" tick={{ fontSize: 12 }} />
              <YAxis tick={{ fontSize: 12 }} tickFormatter={v => `R$${(v/1000).toFixed(0)}k`} />
              <Tooltip formatter={(v: number) => fmt(v)} />
              <Area type="monotone" dataKey="receitas" stroke="#10b981" fill="url(#receitas)" name="Receitas" />
              <Area type="monotone" dataKey="despesas" stroke="#ef4444" fill="url(#despesas)" name="Despesas" />
            </AreaChart>
          </ResponsiveContainer>
        </div>

        {/* Gastos por categoria */}
        <div className="bg-white rounded-xl border border-gray-200 p-6">
          <h2 className="text-base font-semibold text-gray-900 mb-4">Despesas por Categoria</h2>
          {summary.category_breakdown?.length > 0 ? (
            <>
              <ResponsiveContainer width="100%" height={160}>
                <PieChart>
                  <Pie
                    data={summary.category_breakdown}
                    dataKey="amount"
                    nameKey="category"
                    cx="50%"
                    cy="50%"
                    innerRadius={50}
                    outerRadius={70}
                  >
                    {summary.category_breakdown.map((_, i) => (
                      <Cell key={i} fill={COLORS[i % COLORS.length]} />
                    ))}
                  </Pie>
                  <Tooltip formatter={(v: number) => fmt(v)} />
                </PieChart>
              </ResponsiveContainer>
              <div className="space-y-1.5 mt-2">
                {summary.category_breakdown.slice(0, 5).map((c, i) => (
                  <div key={c.category} className="flex items-center justify-between text-sm">
                    <div className="flex items-center gap-2">
                      <div className="w-2.5 h-2.5 rounded-full" style={{ background: COLORS[i % COLORS.length] }} />
                      <span className="text-gray-600 capitalize">{c.category}</span>
                    </div>
                    <span className="font-medium text-gray-900">{c.percent.toFixed(0)}%</span>
                  </div>
                ))}
              </div>
            </>
          ) : (
            <p className="text-sm text-gray-400 text-center py-8">Sem dados de despesas</p>
          )}
        </div>
      </div>

      {/* Metas */}
      {summary.goals_progress?.length > 0 && (
        <div className="bg-white rounded-xl border border-gray-200 p-6">
          <div className="flex items-center gap-2 mb-4">
            <Target className="w-4 h-4 text-emerald-600" />
            <h2 className="text-base font-semibold text-gray-900">Progresso das Metas</h2>
          </div>
          <div className="space-y-4">
            {summary.goals_progress.map(g => (
              <div key={g.goal_id}>
                <div className="flex justify-between text-sm mb-1">
                  <span className="text-gray-700 font-medium">{g.name}</span>
                  <span className="text-gray-500">{fmt(g.current_amount)} / {fmt(g.target_amount)}</span>
                </div>
                <div className="h-2 bg-gray-100 rounded-full overflow-hidden">
                  <div
                    className="h-full bg-emerald-500 rounded-full transition-all"
                    style={{ width: `${Math.min(g.progress, 100)}%` }}
                  />
                </div>
                <p className="text-xs text-gray-400 mt-0.5 text-right">{g.progress.toFixed(0)}%</p>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  )
}
