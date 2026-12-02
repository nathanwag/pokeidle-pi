#!/bin/sh
# Amostra temperatura, throttling, potência interna (soma V×A dos trilhos do PMIC) e RAM do servidor.
# Uso no servidor: sh measure.sh [segundos=180] [intervalo=5]
set -eu
dur=${1:-180}; step=${2:-5}; end=$(( $(date +%s) + dur ))
while [ "$(date +%s)" -lt "$end" ]; do
  t=$(sudo vcgencmd measure_temp | sed 's/[^0-9.]//g')
  w=$(sudo vcgencmd pmic_read_adc | awk '
    / current\(/ { split($2, a, "="); n=$1; sub(/_A$/, "", n); i[n]=a[2]+0 }
    / volt\(/    { split($2, a, "="); n=$1; sub(/_V$/, "", n); v[n]=a[2]+0 }
    END { for (k in i) if (k in v) s += i[k]*v[k]; printf "%.3f", s }')
  m=$(free -m | awk '/^Mem:/ {print $3}')
  echo "$t $w $m"
  sleep "$step"
done | awk -v thr="$(sudo vcgencmd get_throttled)" '
  { n++; ts+=$1; ws+=$2; ms+=$3; if (n==1||$1<tmin) tmin=$1; if ($1>tmax) tmax=$1; if ($3>mmax) mmax=$3 }
  END { printf "amostras=%d temp=%.1f-%.1fC (média %.1f) potencia_media=%.2fW ram_media=%dMiB ram_max=%dMiB %s\n", n, tmin, tmax, ts/n, ws/n, ms/n, mmax, thr }'
