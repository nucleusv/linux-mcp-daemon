# LVM2 reports

The pvs, vgs and lvs handlers call fixed LVM2 utilities with JSON output and byte units. The daemon checks executable availability at startup and again on discovery and invocation. Worker warnings accompany report rows.
