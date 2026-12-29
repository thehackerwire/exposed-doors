import type { Finding, Listener, Report } from './types';

export function buildMockReport(): Report {
  const listeners: Listener[] = [
    { proto: 'tcp', addr: '*', port: 22, pid: 1, process: 'sshd', path: '/usr/sbin/sshd', cmdline: '/usr/sbin/sshd -D', user: 'root', exposure: 'wildcard', service: 'SSH', note: '' },
    { proto: 'tcp', addr: '*', port: 445, pid: 812, process: 'smbd', path: '/usr/sbin/smbd', cmdline: 'smbd --foreground --no-process-group', user: 'root', exposure: 'wildcard', service: 'SMB', note: '' },
    { proto: 'tcp', addr: '*', port: 3306, pid: 930, process: 'mysqld', path: '/usr/sbin/mysqld', cmdline: '/usr/sbin/mysqld --basedir=/usr', user: 'mysql', exposure: 'wildcard', service: 'MySQL', note: '' },
    { proto: 'tcp', addr: '192.168.1.20', port: 8080, pid: 1204, process: 'node', path: '/usr/local/bin/node', cmdline: 'node /srv/app/server.js', user: 'deploy', exposure: 'network', service: 'HTTP proxy', note: '' },
    { proto: 'tcp', addr: '*', port: 11434, pid: 2201, process: 'ollama', path: '/usr/local/bin/ollama', cmdline: 'ollama serve', user: 'demo', exposure: 'wildcard', service: '', note: '' },
    { proto: 'tcp', addr: '*', port: 3000, pid: 2488, process: 'node', path: '/usr/local/bin/node', cmdline: 'node vite --host', user: 'demo', exposure: 'wildcard', service: 'Node.js', note: '' },
    { proto: 'udp', addr: '*', port: 5353, pid: 640, process: 'avahi-daemon', path: '/usr/sbin/avahi-daemon', cmdline: 'avahi-daemon: running', user: 'avahi', exposure: 'wildcard', service: 'mDNS', note: '' },
    { proto: 'tcp', addr: '127.0.0.1', port: 5432, pid: 931, process: 'postgres', path: '/usr/lib/postgresql/16/bin/postgres', cmdline: '/usr/lib/postgresql/16/bin/postgres', user: 'postgres', exposure: 'loopback', service: 'PostgreSQL', note: '' },
    { proto: 'tcp', addr: '127.0.0.1', port: 6379, pid: 1010, process: 'redis-server', path: '/usr/bin/redis-server', cmdline: 'redis-server 127.0.0.1:6379', user: 'redis', exposure: 'loopback', service: 'Redis', note: '' },
    { proto: 'tcp', addr: '127.0.0.1', port: 9222, pid: 3050, process: 'chrome', path: '/opt/google/chrome/chrome', cmdline: '/opt/google/chrome/chrome --remote-debugging-port=9222', user: 'demo', exposure: 'loopback', service: '', note: '' },
    { proto: 'tcp', addr: '127.0.0.1', port: 33060, pid: 930, process: 'mysqld', path: '/usr/sbin/mysqld', cmdline: '/usr/sbin/mysqld --basedir=/usr', user: 'mysql', exposure: 'loopback', service: '', note: '' },
  ];
  const findings: Finding[] = [
    { severity: 'critical', title: 'Docker API (unauthenticated) not found', detail: '' },
  ];
  findings.splice(0, 1);
  findings.push(
    { severity: 'high', title: 'mysqld (MySQL) listening on *:3306', detail: 'MySQL is a sensitive service. Restrict it to localhost or protect it with the firewall.' },
    { severity: 'high', title: 'Share "public" allows guest access', detail: '/srv/public is shared over SMB without requiring an account.' },
    { severity: 'medium', title: 'sshd (SSH) listening on *:22', detail: 'SSH is a sensitive service. Restrict it to localhost or protect it with the firewall.' },
    { severity: 'medium', title: 'smbd (SMB) listening on *:445', detail: 'SMB is a sensitive service. Restrict it to localhost or protect it with the firewall.' },
    { severity: 'medium', title: 'ollama listening on *:11434', detail: '1 listener(s) bound to a non-loopback address.' },
    { severity: 'medium', title: 'Process attribution incomplete', detail: 'The system reports 19 listening TCP sockets but only 11 could be mapped to a process. An elevated scan will attribute the rest.' },
    { severity: 'low', title: 'node (Node.js) listening on *:3000', detail: 'Development servers bound to all interfaces are a common accidental exposure.' },
    { severity: 'info', title: 'Running without elevated privileges', detail: 'Listeners owned by other users and some firewall details are hidden. Use "Rescan as administrator" for full visibility.' },
  );
  return {
    version: '1.0.0',
    timestamp: new Date().toISOString(),
    durationMs: 1830,
    elevated: false,
    options: {
      includeLoopback: true,
      includeIpv6: true,
      includeKernel: false,
      checkFirewall: true,
      checkShares: true,
      checkUpnp: true,
      checkResources: true,
      upnpTimeoutMs: 2500,
    },
    host: {
      hostname: 'demo-host',
      platform: 'linux',
      os: 'Ubuntu 24.04.1 LTS',
      kernel: 'Linux 6.8.0-49-generic',
      arch: 'x86_64',
      uptime: '3d 4h',
      user: 'demo',
      isAdmin: false,
      ipv4: ['192.168.1.20', '10.8.0.2'],
      ipv6: ['fe80::1e2f:5bff:fe3a:9c10'],
    },
    exposure: 67,
    grade: 'HIGH',
    exposedCount: 7,
    loopbackCount: 4,
    hiddenLoopback: 0,
    tcpSystemCount: 19,
    tcpAttributed: 11,
    listeners,
    interfaces: [
      { name: 'eth0', mac: '1c:2f:5b:3a:9c:10', ips: ['192.168.1.20', 'fe80::1e2f:5bff:fe3a:9c10'], up: true, loopback: false },
      { name: 'tun0', mac: '-', ips: ['10.8.0.2'], up: true, loopback: false },
      { name: 'lo', mac: '-', ips: ['127.0.0.1', '::1'], up: true, loopback: true },
    ],
    firewall: {
      name: 'UFW',
      state: 'enabled',
      blockAll: false,
      stealth: false,
      hasStealth: false,
      allowedApps: 0,
      blockedApps: 0,
      profiles: [],
      details: ['Default: deny (incoming), allow (outgoing)', 'New profiles: skip'],
      raw: '',
      error: '',
    },
    shares: [
      { name: 'public', path: '/srv/public', protocol: 'smb', enabled: true, guest: true, readOnly: false, default: false, note: '' },
      { name: '/export/data', path: '/export/data', protocol: 'nfs', enabled: true, guest: false, readOnly: false, default: false, note: '192.168.1.0/24(rw,sync)' },
    ],
    upnp: [
      { usn: 'uuid:7a3b-::urn:schemas-upnp-org:device:InternetGatewayDevice:1', st: 'urn:schemas-upnp-org:device:InternetGatewayDevice:1', location: 'http://192.168.1.1:49152/InternetGatewayDevice.xml', server: 'Linux UPnP/1.0 MiniUPnPd/2.2.1', friendlyName: 'Home Gateway', from: '192.168.1.1' },
    ],
    resources: { cpuPercent: 17.0, memUsed: 5800000000, memTotal: 8400000000, memPercent: 68.5, diskPath: '/', diskUsed: 77200000000, diskTotal: 254000000000, diskPercent: 30.3 },
    findings,
    errors: [],
  };
}
