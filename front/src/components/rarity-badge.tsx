import { RarityLevel } from '@/types';

interface RarityBadgeProps {
  rarity: RarityLevel;
  className?: string;
}

const rarityConfig = {
  common: {
    label: 'Common',
    color: 'text-[#8b8b9a]',
    bg: 'bg-[#8b8b9a]/10',
    border: 'border-[#8b8b9a]/30',
  },
  uncommon: {
    label: 'Uncommon',
    color: 'text-[#5ea35e]',
    bg: 'bg-[#5ea35e]/10',
    border: 'border-[#5ea35e]/30',
  },
  rare: {
    label: 'Rare',
    color: 'text-[#4a8fd9]',
    bg: 'bg-[#4a8fd9]/10',
    border: 'border-[#4a8fd9]/30',
  },
  epic: {
    label: 'Epic',
    color: 'text-[#9d5cc7]',
    bg: 'bg-[#9d5cc7]/10',
    border: 'border-[#9d5cc7]/30',
  },
  legendary: {
    label: 'Legendary',
    color: 'text-[#d4b87c]',
    bg: 'bg-[#d4b87c]/10',
    border: 'border-[#d4b87c]/30',
  },
};

export function RarityBadge({ rarity, className = '' }: RarityBadgeProps) {
  const config = rarityConfig[rarity];
  
  return (
    <span
      className={`inline-flex items-center px-2.5 py-0.5 rounded-full border ${config.bg} ${config.border} ${config.color} ${className}`}
    >
      {config.label}
    </span>
  );
}
