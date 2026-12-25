import DistributionChart from './DistributionChart';

const titles = {
  iso: 'ISO',
  shutterSpeed: 'Shutter speed',
  captureMonth: 'Capture month',
  format: 'File format',
};

/** Renders exposure, capture-date, and format distributions. */
export default function ShootingCharts({ distributions, filter, onSelect, disabled }) {
  return distributions.filter((item) => titles[item.kind]).map((item) => (
    <DistributionChart key={item.kind} title={titles[item.kind]} distribution={item}
      selectedId={filter?.chartKind === item.kind ? filter.categoryId : null}
      onSelect={onSelect} disabled={disabled} />
  ));
}
