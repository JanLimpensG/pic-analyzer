import DistributionChart from './DistributionChart';

const titles = {
  iso: 'ISO',
  shutterSpeed: 'Shutter speed',
  captureMonth: 'Capture month',
  format: 'File format',
};

/** Renders exposure, capture-date, and format distributions. */
export default function ShootingCharts({ distributions }) {
  return distributions.filter((item) => titles[item.kind]).map((item) => (
    <DistributionChart key={item.kind} title={titles[item.kind]} distribution={item} metadata={item.kind !== 'format'} />
  ));
}
