// Vite dev-server launcher that enforces the minimum frontend port (5180) and
// explicitly walks upward to the next free port, rather than relying on
// Vite's own 5173 fallback. strictPort is kept true so the chosen port is
// held exactly; if it is taken between the check and the bind, we advance.
import net from 'node:net'
import { createServer } from 'vite'

const MIN_PORT = 5180
const MAX_ATTEMPTS = 1000

function isPortFree(port) {
  return new Promise((resolve) => {
    const server = net.createServer()
    server.once('error', () => resolve(false))
    server.once('listening', () => server.close(() => resolve(true)))
    server.listen(port, '127.0.0.1')
  })
}

function isAddrInUse(err) {
  return err && err.code === 'EADDRINUSE'
}

async function findFreePort() {
  for (let port = MIN_PORT; port < MIN_PORT + MAX_ATTEMPTS; port++) {
    if (await isPortFree(port)) return port
  }
  throw new Error(`no free frontend port available from ${MIN_PORT}`)
}

async function main() {
  let port = await findFreePort()
  for (;;) {
    try {
      const server = await createServer({
        configFile: 'vite.config.ts',
        server: { port, strictPort: true, host: '127.0.0.1' },
      })
      await server.listen()
      console.log(`Frontend started on port ${port}.`)
      return
    } catch (err) {
      if (isAddrInUse(err)) {
        console.log(`Port ${port} is busy. Trying ${port + 1}...`)
        port++
        continue
      }
      throw err
    }
  }
}

main().catch((err) => {
  console.error(err)
  process.exit(1)
})
