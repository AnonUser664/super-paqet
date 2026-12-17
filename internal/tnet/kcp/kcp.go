package kcp

import (
	"paqet/internal/carrier"
	"paqet/internal/conf"

	"github.com/xtaci/kcp-go/v5"
	"github.com/xtaci/smux"
)

func aplConf(conn *kcp.UDPSession, cfg *conf.KCP) error {
	if err := carrier.Configure(conn, cfg); err != nil {
		return err
	}
	conn.SetDSCP(46)
	return nil
}

func smuxConf(cfg *conf.KCP, conn *kcp.UDPSession) *smux.Config {
	return carrier.MuxConfig(cfg, conn)
}

func ReconfigureReliability(conn *kcp.UDPSession, cfg *conf.KCP) {
	carrier.ReconfigureReliability(conn, cfg)
}
