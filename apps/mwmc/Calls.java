package mw.mwmc;

import java.io.File;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.time.Duration;
import org.bukkit.Bukkit;
import org.bukkit.Location;
import org.bukkit.configuration.file.YamlConfiguration;
import org.bukkit.entity.Player;
import org.bukkit.event.EventHandler;
import org.bukkit.event.Listener;
import org.bukkit.event.block.BlockBreakEvent;
import org.bukkit.event.block.BlockPlaceEvent;
import org.bukkit.event.player.PlayerInteractEvent;
import org.bukkit.event.player.PlayerMoveEvent;
import org.bukkit.plugin.java.JavaPlugin;

public final class Calls extends JavaPlugin implements Listener {
    private HttpClient http;
    private String base = "";
    private String token = "";
    private String self = "";
    private volatile boolean held;
    private String holdText = "Mise a jour en cours";

    @Override
    public void onEnable() {
        File plugins = getDataFolder().getParentFile();
        File link = new File(plugins, "MultiWorker/link.yml");
        if (!link.isFile()) {
            link = new File(plugins, "Zone/config.yml");
        }
        if (link.isFile()) {
            YamlConfiguration yaml = YamlConfiguration.loadConfiguration(link);
            base = yaml.getString("base", "");
            token = yaml.getString("token", "");
        }
        self = System.getProperty("bungeecordName", "");
        http = HttpClient.newBuilder().connectTimeout(Duration.ofSeconds(2)).build();
        Bukkit.getPluginManager().registerEvents(this, this);
        Bukkit.getScheduler().runTaskTimerAsynchronously(this, this::poll, 40L, 20L);
        getLogger().info("ordres du serveur, a part de Zone");
    }

    private void poll() {
        if (base.isEmpty() || token.isEmpty() || self.isEmpty()) {
            return;
        }
        try {
            HttpRequest request = HttpRequest.newBuilder(URI.create(base + "/mwmc?server=" + self))
                    .header("X-Worker-Token", token)
                    .timeout(Duration.ofSeconds(3))
                    .GET()
                    .build();
            HttpResponse<String> response = http.send(request, HttpResponse.BodyHandlers.ofString());
            if (response.statusCode() != 200 || response.body() == null || response.body().isEmpty()) {
                return;
            }
            String body = response.body();
            Bukkit.getScheduler().runTask(this, () -> apply(body));
        } catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
        } catch (Exception ignored) {
        }
    }

    private void apply(String body) {
        for (String line : body.split("\n")) {
            String[] fields = line.split("\t", -1);
            if (fields.length < 1 || fields[0].isEmpty()) {
                continue;
            }
            String text = fields.length > 1 ? fields[1] : "";
            if ("info".equals(fields[0])) {
                tell(text);
            } else if ("hold".equals(fields[0])) {
                held = true;
                holdText = text.isEmpty() ? "Mise a jour en cours" : text;
                tell(holdText);
            } else if ("release".equals(fields[0])) {
                held = false;
                tell("C est reparti");
            }
        }
    }

    private void tell(String text) {
        for (Player player : Bukkit.getOnlinePlayers()) {
            if (local(player)) {
                player.sendTitle("MultiWorker", text, 5, 60, 10);
            }
        }
    }

    @EventHandler
    public void onBreak(BlockBreakEvent event) {
        if (held && local(event.getPlayer())) {
            event.setCancelled(true);
        }
    }

    @EventHandler
    public void onPlace(BlockPlaceEvent event) {
        if (held && local(event.getPlayer())) {
            event.setCancelled(true);
        }
    }

    @EventHandler
    public void onInteract(PlayerInteractEvent event) {
        if (held && local(event.getPlayer())) {
            event.setCancelled(true);
        }
    }

    @EventHandler
    public void onMove(PlayerMoveEvent event) {
        if (!held || !local(event.getPlayer()) || event.getTo() == null) {
            return;
        }
        Location from = event.getFrom();
        Location to = event.getTo();
        if (from.getBlockX() != to.getBlockX() || from.getBlockY() != to.getBlockY() || from.getBlockZ() != to.getBlockZ()) {
            event.setTo(from);
        }
    }

    private boolean local(Player player) {
        if (player.getAddress() == null || player.getAddress().getAddress() == null) {
            return false;
        }
        String host = player.getAddress().getAddress().getHostAddress();
        return "127.0.0.1".equals(host) || "0:0:0:0:0:0:0:1".equals(host);
    }
}
