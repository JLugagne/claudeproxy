import type { ProviderQuota, ProviderQuotasResponse, QuotaGauge } from '../api'
import { formatAgo, formatAmount, formatTimeLeft, formatWholePercent } from '../format'
import { useApi } from '../useApi'
import { quotaTone } from './QuotaMeters'
import { Cell, EmptyRow, Panel, PanelHead, Pill, Th } from './ui'

const REFRESH_MS = 60_000

export function useProviderQuotas(): ProviderQuota[] {
  const { data } = useApi<ProviderQuotasResponse>('/provider-quotas', REFRESH_MS)
  return data?.providers ?? []
}

function primaryGauge(quota: ProviderQuota): QuotaGauge | null {
  return quota.gauges.find((gauge) => gauge.ratio !== null) ?? quota.gauges[0] ?? null
}

function summary(gauge: QuotaGauge): string {
  if (gauge.ratio !== null) return formatWholePercent(gauge.ratio)
  if (gauge.remaining !== null) return `${formatAmount(gauge.remaining, gauge.unit)} left`
  return `${formatAmount(gauge.used, gauge.unit)} spent`
}

function subline(quota: ProviderQuota, gauge: QuotaGauge | null): string {
  if (quota.error && !gauge) return 'refresh failed'
  if (!gauge) return 'loading…'
  const parts: string[] = []
  if (quota.error) parts.push('refresh failed')
  if (gauge.ratio !== null && gauge.remaining !== null) parts.push(`${formatAmount(gauge.remaining, gauge.unit)} left`)
  if (gauge.resetsAt) parts.push(`resets in ${formatTimeLeft(gauge.resetsAt)}`)
  if (parts.length === 0) parts.push(gauge.label.toLowerCase())
  return parts.join(' · ')
}

function ProviderMeter({ quota }: { quota: ProviderQuota }) {
  const gauge = primaryGauge(quota)
  const ratio = gauge?.ratio ?? null
  const percent = ratio === null ? 0 : Math.min(100, Math.max(0, ratio * 100))

  return (
    <div className="meter">
      <div className="meter-head">
        <span className="meter-label">{quota.provider}</span>
        <span className="meter-value">{gauge ? summary(gauge) : '—'}</span>
      </div>
      {ratio !== null ? (
        <div
          className="meter-track"
          role="progressbar"
          aria-label={`${quota.provider} usage`}
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={Math.round(percent)}
        >
          <div className={`meter-fill meter-fill--${quotaTone(ratio)}`} style={{ width: `${percent}%` }} />
        </div>
      ) : null}
      <span className="meter-sub">{subline(quota, gauge)}</span>
    </div>
  )
}

/** One sidebar card per polled provider. Renders nothing when no provider has
 *  quota polling configured. */
export function ProviderQuotaMeters() {
  const providers = useProviderQuotas()

  return (
    <>
      {providers.map((quota) => (
        <div className="side-card" key={quota.provider}>
          <ProviderMeter quota={quota} />
        </div>
      ))}
    </>
  )
}

function GaugeRow({ gauge, last }: { gauge: QuotaGauge; last: boolean }) {
  const ratio = gauge.ratio
  return (
    <div className={last ? 'trow trow--last' : 'trow'}>
      <Cell grow className="cell-sm primary ellipsis">
        {gauge.label}
      </Cell>
      <Cell w={110} right className="mono cell-sm muted">
        {formatAmount(gauge.used, gauge.unit)}
      </Cell>
      <Cell w={110} right className="mono cell-sm muted">
        {formatAmount(gauge.limit, gauge.unit)}
      </Cell>
      <Cell w={110} right className="mono cell-sm primary">
        {formatAmount(gauge.remaining, gauge.unit)}
      </Cell>
      <Cell w={90} right className="mono cell-sm muted">
        {gauge.resetsAt ? formatTimeLeft(gauge.resetsAt) : '—'}
      </Cell>
      <Cell w={110}>
        {ratio !== null ? (
          <div className="meter-track" style={{ width: '100%' }}>
            <div className={`meter-fill meter-fill--${quotaTone(ratio)}`} style={{ width: `${ratio * 100}%` }} />
          </div>
        ) : null}
      </Cell>
    </div>
  )
}

function ProviderQuotaPanel({ quota }: { quota: ProviderQuota }) {
  return (
    <Panel>
      <PanelHead
        title={quota.provider}
        subtitle={`${quota.kind} · updated ${formatAgo(quota.fetchedAt)}`}
        action={quota.error ? <Pill tone="warning">refresh failed</Pill> : undefined}
      />
      {quota.error ? <p className="panel-sub">{quota.error}</p> : null}
      <div className="table">
        <div className="thead">
          <Th grow>Figure</Th>
          <Th w={110} right>
            Used
          </Th>
          <Th w={110} right>
            Limit
          </Th>
          <Th w={110} right>
            Left
          </Th>
          <Th w={90} right>
            Resets in
          </Th>
          <Th w={110}>Usage</Th>
        </div>
        {quota.gauges.length === 0 ? (
          <EmptyRow message={quota.error ? 'No reading yet.' : 'Waiting for the first refresh…'} />
        ) : (
          quota.gauges.map((gauge, index) => (
            <GaugeRow key={`${gauge.label}-${gauge.unit}`} gauge={gauge} last={index === quota.gauges.length - 1} />
          ))
        )}
      </div>
    </Panel>
  )
}

/** The full detail of every polled provider, for the quota page. */
export function ProviderQuotaPanels() {
  const providers = useProviderQuotas()
  if (providers.length === 0) return null
  return (
    <>
      {providers.map((quota) => (
        <ProviderQuotaPanel key={quota.provider} quota={quota} />
      ))}
    </>
  )
}
