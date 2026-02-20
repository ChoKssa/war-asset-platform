import { AssetStatus } from '@/types';

interface StatusBadgeProps {
  status: AssetStatus;
  className?: string;
}

const statusConfig = {
  owned: {
    label: 'In Vault',
    color: 'text-[#5ea35e]',
    bg: 'bg-[#5ea35e]/10',
  },
  listed: {
    label: 'Listed for Sale',
    color: 'text-[#4a8fd9]',
    bg: 'bg-[#4a8fd9]/10',
  },
  sold: {
    label: 'Sold',
    color: 'text-[#8b8b9a]',
    bg: 'bg-[#8b8b9a]/10',
  },
  'in-transit': {
    label: 'In Transit',
    color: 'text-[#d4b87c]',
    bg: 'bg-[#d4b87c]/10',
  },
  verification: {
    label: 'Under Verification',
    color: 'text-[#c9a961]',
    bg: 'bg-[#c9a961]/10',
  },
};

export function StatusBadge({ status, className = '' }: StatusBadgeProps) {
  const config = statusConfig[status];
  
  return (
    <span
      className={`inline-flex items-center px-3 py-1 rounded-full ${config.bg} ${config.color} ${className}`}
    >
      {config.label}
    </span>
  );
}
